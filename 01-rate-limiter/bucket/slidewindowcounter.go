package bucket

import  (
	"time"
)


type SlideWindowCounter struct {
	Threshold int
	Q []int
	WindowSize int // in seconds
}


func (swc SlideWindowCounter) AddLog() bool {
	cleanupTask(swc)
	startts := (time.Now().Unix() % swc.WindowSize)*swc.WindowSize // current time window start
	// currwRate := (time.Now().Unix()-startts)/swc.WindowSize
	prevwRate := (startts-(time.Now().Unix()-swc.WindowSize))/swc.windowSize
	currwRequestsCt := 0
	for i := len(swc.Q); i >= 0; i-- {
		if swc.Q[i] < startts {
			break
		}
		currwRequestsCt++
	}
	previouswRequestsCt := len(swc.Q) - currwRequestsCt
	if currwRequestsCt+previouswRequestCt*prevwRate >= lb.Threshold {
		return false // drops the request
	}
	lb.Q = append(lb.Q, time.Now().Unix())
	return true // request enqueued
}


func cleanupTask(swc *SlideWindowCounter) {
	for {
		min := 0
		// overlapstart := time.Now().Unix() - swc.WindowSize // current overlap start

	        prevstartts := ((time.Now().Unix() % swc.WindowSize)-1)*swc.WindowSize // previous time window start
		for ; min < len(swl.Q) && swl.Q[i] < prevstartts; min++ {
		}
		if min <= 0 {
			continue
		}
		lb.Q = lb.Q[min:] // removes outdated entries (older than the overlapping window)
	}
}
