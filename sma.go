package indicator

import (
	"math"
)

type SMA struct {
	period int
	sum    float64
	count  int
	values []float64
	idx    int
	value  float64
}

func NewSMA(period int) *SMA {
	if period <= 0 {
		panic("indicator: SMA period must be positive")
	}
	return &SMA{
		period: period,
		values: make([]float64, period),
	}
}

func (s *SMA) Update(bar *Bar) float64 {
	val := bar.Close
	if s.count >= s.period {
		s.sum -= s.values[s.idx]
	} else {
		s.count++
	}

	s.values[s.idx] = val
	s.sum += val
	s.idx++
	if s.idx == s.period {
		s.idx = 0
		// Recompute the window sum to bound floating-point drift.
		s.sum = 0
		for _, v := range s.values {
			s.sum += v
		}
	}

	if s.count == s.period {
		s.value = s.sum / float64(s.period)
	} else {
		s.value = 0
	}
	return s.value
}

// stdDev returns the population standard deviation of the current window.
func (s *SMA) stdDev() float64 {
	sumSq := 0.0
	for _, v := range s.values {
		d := v - s.value
		sumSq += d * d
	}
	return math.Sqrt(sumSq / float64(s.period))
}

func (s *SMA) Value() float64 {
	return s.value
}

func (s *SMA) IsReady() bool {
	return s.count >= s.period
}
