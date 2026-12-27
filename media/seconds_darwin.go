package media

import (
	"math"
	"time"
)

// seconds converts a floating-point number of seconds to a Duration, clamping
// negative, NaN, infinite, and overflowing values.
func seconds(s float64) time.Duration {
	if math.IsNaN(s) || s <= 0 {
		return 0
	}
	ns := s * float64(time.Second)
	if math.IsInf(ns, 1) || ns >= float64(math.MaxInt64) {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(ns)
}
