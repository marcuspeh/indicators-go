package indicator

import "testing"

func expectPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: expected panic for invalid parameter", name)
		}
	}()
	fn()
}

func TestConstructorValidation(t *testing.T) {
	expectPanic(t, "NewSMA(0)", func() { NewSMA(0) })
	expectPanic(t, "NewSMA(-1)", func() { NewSMA(-1) })
	expectPanic(t, "NewEMA(0)", func() { NewEMA(0) })
	expectPanic(t, "NewEMA(-1)", func() { NewEMA(-1) })
	expectPanic(t, "NewRSI(0)", func() { NewRSI(0) })
	expectPanic(t, "NewATR(0)", func() { NewATR(0) })
	expectPanic(t, "NewROC(0)", func() { NewROC(0) })
	expectPanic(t, "NewMinMax(0)", func() { NewMinMax(0) })
	expectPanic(t, "NewBollingerBands(0, 2)", func() { NewBollingerBands(0, 2) })
	expectPanic(t, "NewMACD(12, 0, 9)", func() { NewMACD(12, 0, 9) })
	expectPanic(t, "NewMACD(12, 12, 9)", func() { NewMACD(12, 12, 9) })
	expectPanic(t, "NewMACD(26, 12, 9)", func() { NewMACD(26, 12, 9) })
}
