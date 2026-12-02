package bucket

import  (
	"time"
)

type LeakingBucket struct {
	Size int
	Q []int
	OutflowRate float32 // per second
	OutflowInterval int // in seconds
}


func (lb LeakingBucket) AddRequest(k int) bool {
	if len(lb.Q) >= lb.Size {
		return false // drops the request
	}
	lb.Q = append(lb.Q, k)
	return true // request enqueued
}


func (lb LeakingBucket) StartOutflow() {
	pullerTicker := time.Tick(time.Duration(tb.OutflowInterval) * 1000 * time.Millisecond)
	go pullTask(pullerTicker, &lb)

}

func pullTask(puller <-chan time.Time, lb *LeakingBucket) {
	for {
		<-puller
		sumup := int(tb.OutflowRate*float32(tb.OutflowInterval))
		if len(lb.Q) <= 0 {
			continue
		}
		min := 0
		if len(lb.Q) < sumup {
			min = len(lb.Q)
		} else {
			min = sumup
		}
		// Process lb.Q[:min]
		lb.Q = lb.Q[min:]
	}
}
