package indicator

// Indicator defines the interface for a technical analysis indicator.
type Indicator interface {
	// Update adds a new price bar to the indicator and returns its latest calculated value.
	// Indicators return 0 until IsReady reports true.
	Update(bar *Bar) float64
	// Value returns the most recently calculated value of the indicator, or 0 if not ready.
	Value() float64
	// IsReady checks if the indicator has enough historical data to produce a valid value.
	IsReady() bool
}

var (
	_ Indicator = (*SMA)(nil)
	_ Indicator = (*EMA)(nil)
	_ Indicator = (*RSI)(nil)
	_ Indicator = (*MACD)(nil)
	_ Indicator = (*ATR)(nil)
	_ Indicator = (*OBV)(nil)
	_ Indicator = (*ROC)(nil)
)
