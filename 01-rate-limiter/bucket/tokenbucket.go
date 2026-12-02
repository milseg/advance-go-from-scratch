package bucket

import  (
	"time"
)

type TokenBucket struct {
	Size int
	Amount int
	RefillRate float32 // per second
	RefillInterval int // in seconds
}


func (tb TokenBucket) ConsumeToken() bool {
	if tb.Amount <= 0 {
		return false
	}
	tb.Amount--
	return true
}


func (tb TokenBucket) StartRefiller() {
	fillerTicker := time.Tick(time.Duration(tb.RefillInterval) * 1000 * time.Millisecond)
	go refillTask(fillerTicker, &tb)

}

func refillTask(filler <-chan time.Time, tb *TokenBucket) {
	for {
		<-filler
		sumup := int(tb.RefillRate*float32(tb.RefillInterval))
		if tb.Amount + sumup >= tb.Size {
			tb.Amount = tb.Size
			continue
		}
		tb.Amount += sumup
	}
}
