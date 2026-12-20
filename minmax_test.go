package indicator

import "testing"

func TestMinMaxSlidingWindow(t *testing.T) {
	mm := NewMinMax(3)
	closes := []float64{3, 1, 2, 5, 4}
	wantMin := []float64{0, 0, 1, 1, 2}
	wantMax := []float64{0, 0, 3, 5, 5}
	for i, c := range closes {
		minVal, maxVal := mm.Update(&Bar{Close: c})
		if minVal != wantMin[i] || maxVal != wantMax[i] {
			t.Fatalf("bar %d: got (%f, %f), want (%f, %f)", i, minVal, maxVal, wantMin[i], wantMax[i])
		}
	}
}
