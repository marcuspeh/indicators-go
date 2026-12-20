package indicator

import "testing"

func TestEMAWarmupReturnsZero(t *testing.T) {
	ema := NewEMA(3)
	closes := []float64{1, 2, 3, 4}
	for i, c := range closes {
		val := ema.Update(&Bar{Close: c})
		if i < 2 {
			if ema.IsReady() || val != 0 || ema.Value() != 0 {
				t.Fatalf("bar %d: expected unready 0, got val=%f value=%f ready=%v", i, val, ema.Value(), ema.IsReady())
			}
		} else if !ema.IsReady() || val == 0 || val != ema.Value() {
			t.Fatalf("bar %d: expected ready non-zero value, got val=%f value=%f ready=%v", i, val, ema.Value(), ema.IsReady())
		}
	}
	if ema.Value() != 3 {
		t.Fatalf("expected EMA(3) = 3 after [1,2,3,4], got %f", ema.Value())
	}
}

func TestATRWarmupReturnsZero(t *testing.T) {
	atr := NewATR(3)
	bars := []*Bar{
		{High: 2, Low: 1, Close: 1.5},
		{High: 3, Low: 2, Close: 2.5},
		{High: 4, Low: 3, Close: 3.5},
		{High: 5, Low: 4, Close: 4.5},
	}
	for i, b := range bars {
		val := atr.Update(b)
		if i < 3 {
			if atr.IsReady() || val != 0 || atr.Value() != 0 {
				t.Fatalf("bar %d: expected unready 0, got val=%f value=%f ready=%v", i, val, atr.Value(), atr.IsReady())
			}
		} else if !atr.IsReady() || val == 0 || val != atr.Value() {
			t.Fatalf("bar %d: expected ready non-zero value, got val=%f value=%f ready=%v", i, val, atr.Value(), atr.IsReady())
		}
	}
}
