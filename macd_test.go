package indicator

import (
	"math"
	"testing"
)

func TestMACDSeedingAndWarmup(t *testing.T) {
	m := NewMACD(2, 3, 2)
	closes := []float64{1, 3, 2, 6, 4}

	for i, c := range closes {
		val := m.Update(&Bar{Close: c})
		switch i {
		case 0, 1:
			if val != 0 || m.IsReady() {
				t.Fatalf("bar %d: expected unready 0, got %f ready=%v", i, val, m.IsReady())
			}
		case 2:
			// Fast EMA seeded as SMA(close[1], close[2]) = 2.5,
			// slow EMA seeded as SMA(close[0..2]) = 2.0, but MACD is not
			// ready until the signal EMA is ready, so it returns 0.
			if val != 0 || m.IsReady() {
				t.Fatalf("bar 2: got %f ready=%v, want 0 ready=false", val, m.IsReady())
			}
		case 3:
			if !m.IsReady() {
				t.Fatalf("bar 3: expected MACD to be ready")
			}
			if math.Abs(val-(4.833333333333333-4.0)) > 1e-9 {
				t.Fatalf("bar 3: got macd %f, want %f", val, 4.833333333333333-4.0)
			}
			if math.Abs(m.Signal()-0.6666666666666666) > 1e-9 {
				t.Fatalf("bar 3: got signal %f, want %f", m.Signal(), 0.6666666666666666)
			}
			if math.Abs(m.Histogram()-(val-m.Signal())) > 1e-9 {
				t.Fatalf("bar 3: got hist %f, want %f", m.Histogram(), val-m.Signal())
			}
		case 4:
			if math.Abs(val-(4.277777777777778-4.0)) > 1e-9 {
				t.Fatalf("bar 4: got macd %f, want %f", val, 4.277777777777778-4.0)
			}
		}
	}
}
