package indicator

import "testing"

func TestRSIFlatPrices(t *testing.T) {
	rsi := NewRSI(3)
	for i := 0; i < 5; i++ {
		rsi.Update(&Bar{Close: 100})
	}
	if !rsi.IsReady() {
		t.Fatalf("RSI should be ready after period bars")
	}
	if rsi.Value() != 0 {
		t.Fatalf("RSI on flat prices: got %f, want 0", rsi.Value())
	}
}

func TestRSIRisingPrices(t *testing.T) {
	rsi := NewRSI(3)
	for i := 0; i < 5; i++ {
		rsi.Update(&Bar{Close: float64(100 + i)})
	}
	if rsi.Value() != 100 {
		t.Fatalf("RSI on rising prices: got %f, want 100", rsi.Value())
	}
}
