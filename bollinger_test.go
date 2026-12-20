package indicator

import (
	"math"
	"testing"
)

func TestBollingerBandsSlidingWindow(t *testing.T) {
	bb := NewBollingerBands(2, 1)
	closes := []float64{1, 3, 5}
	for i, c := range closes {
		up, mid, low := bb.Update(&Bar{Close: c})
		if i == 0 {
			if up != 0 || mid != 0 || low != 0 {
				t.Fatalf("bar 0: expected 0s before ready, got (%f, %f, %f)", up, mid, low)
			}
			continue
		}
		midWant := float64(c - 1) // avg of last two closes
		upWant := midWant + 1
		lowWant := midWant - 1
		if math.Abs(up-upWant) > 1e-9 || math.Abs(mid-midWant) > 1e-9 || math.Abs(low-lowWant) > 1e-9 {
			t.Fatalf("bar %d: got (%f, %f, %f), want (%f, %f, %f)", i, up, mid, low, upWant, midWant, lowWant)
		}
	}
}
