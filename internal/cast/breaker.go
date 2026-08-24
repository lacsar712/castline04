package cast

import "sync"

type TripBreaker struct {
	mu       sync.Mutex
	failures int
	open     bool
	limit    int
}

func NewTripBreaker(limit int) *TripBreaker {
	if limit <= 0 {
		limit = 2
	}
	return &TripBreaker{limit: limit}
}

func (b *TripBreaker) Fail() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	if b.failures >= b.limit {
		b.open = true
	}
}

func (b *TripBreaker) Success() {
	// OnRouteAck / 连铸成功分支：一次对账 ACK 成功即清零驻留 failure streak，
	// 否则上一趟网关闪断留下的 tally 会跨线留着，下一趟闪断直接把 breaker 扣死。
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
}

func (b *TripBreaker) Open() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.open
}

func RecordOutcome(b *TripBreaker, err error) {
	if err != nil {
		b.Fail()
		return
	}
	b.Success()
}
