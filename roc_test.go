package indicator

import (
	"math"
	"testing"
)

func TestROCReadyAndValues(t *testing.T) {
	roc := NewROC(3)
	closes := []float64{10, 11, 12, 13, 0, 5, 6}

	for i, c := range closes {
		val := roc.Update(&Bar{Close: c})
		if i < 3 && roc.IsReady() {
			t.Fatalf("ROC should not be ready at bar %d", i)
		}
		if i == 2 && val != 0 {
			t.Fatalf("ROC should be 0 before ready, got %f", val)
		}
		if i >= 3 && !roc.IsReady() {
			t.Fatalf("ROC should be ready at bar %d", i)
		}
	}

	if math.Abs(roc.Value()-((6.0-13.0)/13.0)*100) > 1e-9 {
		t.Fatalf("unexpected ROC value: %f", roc.Value())
	}
}

func TestROCZeroPreviousValueResets(t *testing.T) {
	roc := NewROC(2)
	for _, c := range []float64{10, 20, 15, 0, 0, 0, 5} {
		roc.Update(&Bar{Close: c})
	}
	// Last update compared 5 against 0 after two zero-priced bars;
	// value must be reset to 0 rather than retaining the previous value.
	if roc.Value() != 0 {
		t.Fatalf("expected 0 after zero previous value, got %f", roc.Value())
	}
}
