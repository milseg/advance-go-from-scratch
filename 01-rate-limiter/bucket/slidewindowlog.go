package bucket

import  (
	"time"
)


type SlideWindowLog struct {
	Threshold int
	Q []int
	WindowSize int // in seconds
}


func (swl SlideWindowLog) AddLog() bool {
	if len(swl.Q) >= lb.Threshold {
		return false // drops the request
	}
	lb.Q = append(lb.Q, time.Now().Unix())
	return true // request enqueued
}


func (swl SlideWindowLog) ScheduleCleanup() {
	cleanerTicker := time.Tick(time.Duration(swl.WindowSize) * 1000 * time.Millisecond)
	go cleanupTask(cleanerTicket, &swl)

}

func cleanupTask(cleaner <-chan time.Time, swl *SlideWindowLog) {
	for {
		<-cleaner
		min := 0
		startts := (time.Now().Unix() % swl.WindowSize)*swl.WindowSize // current time window start
		for ; min < len(swl.Q) && swl.Q[i] < startts; min++ {
		}
		if min <= 0 {
			continue
		}
		lb.Q = lb.Q[min:] // removes outdated entries (older than the current window)
	}
}
