package main

import (
	"encoding/json/v2"
	"log"
	"math/rand/v2"
	"net/http"
	"sync/atomic"
	"time"
)

type job struct {
	taskID int
	n      int
}

type result struct {
	TaskID int `json:"taskId"`
	Result int `json:"result"`
}

type task struct {
	id    int
	n     int
	reply chan result
}

type pool struct {
	jobs chan task
}

func newPool(workers, queue int) *pool {
	p := &pool{jobs: make(chan task, queue)}
	for range workers {
		go func() {
			for t := range p.jobs {
				t.reply <- result{TaskID: t.id, Result: fib(t.n)}
			}
		}()
	}
	return p
}

func (p *pool) submit(j job) result {
	reply := make(chan result, 1)
	p.jobs <- task{id: j.taskID, n: j.n, reply: reply}
	return <-reply
}

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	p := newPool(3, 256)
	start := time.Now()
	var nextID atomic.Int64

	mux := http.NewServeMux()
	mux.HandleFunc("GET /fib", func(w http.ResponseWriter, r *http.Request) {
		j := job{taskID: int(nextID.Add(1)), n: 41 + rand.IntN(5)}
		log.Printf("begin task %d n=%d at %.3fs", j.taskID, j.n, time.Since(start).Seconds())

		res := p.submit(j)
		log.Printf("end task %d result=%d at %.3fs", res.TaskID, res.Result, time.Since(start).Seconds())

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

	log.Fatal(http.ListenAndServe(":3000", mux))
}
