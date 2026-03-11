package resource

import "time"

// Timer tracks the elapsed time and the delta between updates.
type Timer struct {
	Delta   time.Duration
	Elapsed time.Duration
}

func (t *Timer) Tick(delta time.Duration) {
	t.Delta = delta
	t.Elapsed += delta
}
