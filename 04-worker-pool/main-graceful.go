//go:build ignore

package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type result struct {
	TaskID int `json:"taskId"`
	Result int `json:"result"`
}

type task struct {
	id, n int
	ctx   context.Context
	reply chan result
}

type pool struct {
	jobs chan task
	quit chan struct{}
	wg   sync.WaitGroup
}

func newPool(workers, queue int) *pool {
	p := &pool{jobs: make(chan task, queue), quit: make(chan struct{})}
	for range workers {
		p.wg.Go(func() {
			for {
				select {
				case t := <-p.jobs:
					if t.ctx.Err() != nil {
						continue
					}
					t.reply <- result{TaskID: t.id, Result: fib(t.n)}
				case <-p.quit:
					return
				}
			}
		})
	}
	return p
}

func (p *pool) submit(ctx context.Context, id, n int) (result, error) {
	reply := make(chan result, 1)
	t := task{id: id, n: n, ctx: ctx, reply: reply}

	select {
	case p.jobs <- t:
	case <-ctx.Done():
		return result{}, ctx.Err()
	}

	select {
	case res := <-reply:
		return res, nil
	case <-ctx.Done():
		return result{}, ctx.Err()
	}
}

// A quit channel plus cancellation-aware submit lets a timed-out Shutdown stop workers without closing jobs and risking a channel send panic.
func (p *pool) close() {
	close(p.quit)
	p.wg.Wait()
}

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	p := newPool(3, 256)
	baseCtx, cancelWork := context.WithCancel(context.Background())
	defer cancelWork()
	var nextID atomic.Int64

	mux := http.NewServeMux()
	mux.HandleFunc("GET /fib", func(w http.ResponseWriter, r *http.Request) {
		id, n := int(nextID.Add(1)), 41+rand.IntN(5)
		res, err := p.submit(r.Context(), id, n)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		body, err := json.Marshal(res)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("alive"))
	})

	srv := &http.Server{
		Addr:        ":3000",
		Handler:     mux,
		BaseContext: func(net.Listener) context.Context { return baseCtx },
	}
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Printf("listen: %v", err)
			stop()
		}
	}()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown: %v", err)
		cancelWork()
	}
	p.close()
}
