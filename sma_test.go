package indicator

import "testing"

func TestSMASlidingWindow(t *testing.T) {
	sma := NewSMA(3)
	closes := []float64{1, 2, 3, 4, 5}
	want := []float64{0, 0, 2, 3, 4}
	for i, c := range closes {
		if got := sma.Update(&Bar{Close: c}); got != want[i] {
			t.Fatalf("bar %d: got %f, want %f", i, got, want[i])
		}
	}
}
