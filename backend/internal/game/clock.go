package game

import "time"

// Clock is a countdown that can run faster than real time.
type Clock struct {
	anchor time.Time
	left   time.Duration
	rate   float64
}

func newClock(now time.Time, limit time.Duration) Clock {
	return Clock{anchor: now, left: limit, rate: 1}
}

// Left is the time shown on the bomb.
func (c Clock) Left(now time.Time) time.Duration {
	return max(0, c.left-time.Duration(float64(now.Sub(c.anchor))*c.rate))
}

// Until is the real time before the countdown reaches zero.
func (c Clock) Until(now time.Time) time.Duration {
	return time.Duration(float64(c.Left(now)) / c.rate)
}

// Rate is how fast the countdown runs, 1 being real time.
func (c Clock) Rate() float64 { return c.rate }

func (c *Clock) setRate(now time.Time, rate float64) {
	*c = Clock{anchor: now, left: c.Left(now), rate: rate}
}

// Shows reports whether digit is on the display (m:ss, seconds rounded up).
func (c Clock) Shows(digit int, now time.Time) bool {
	s := int((c.Left(now) + time.Second - 1) / time.Second)
	return s >= 600 && s/600 == digit || s/60%10 == digit || s%60/10 == digit || s%10 == digit
}
