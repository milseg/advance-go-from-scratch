package bucket

import  (
	"time"
)

type FixedWindow struct {
	Threshold int
	Amount int
	RefillInterval int // in seconds
}


func (fw FixedWindow) IncrementCounter() bool {
	if fw.Amount >= fw.Threshold {
		return false // drops the request
	}
	fw.Amount++
	return true
}


func (fw FixedWindow) WindowsWorker() {
	counterTicker := time.Tick(time.Duration(tb.ResetInterval) * 1000 * time.Millisecond)
	go resetTask(counterTicker, &tb)

}

func resetTask(counter <-chan time.Time, fw *FixedWindow) {
	for {
		<-counter
		fw.Amount = 0
	}
}
