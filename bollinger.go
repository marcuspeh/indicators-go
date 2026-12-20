package indicator

type BollingerBands struct {
	sma    *SMA
	stdDev float64
	upper  float64
	middle float64
	lower  float64
}

func NewBollingerBands(period int, stdDev float64) *BollingerBands {
	if period <= 0 {
		panic("indicator: BollingerBands period must be positive")
	}
	return &BollingerBands{
		sma:    NewSMA(period),
		stdDev: stdDev,
	}
}

// Update uses the population standard deviation (matching TA-Lib BBANDS).
func (b *BollingerBands) Update(bar *Bar) (float64, float64, float64) {
	b.middle = b.sma.Update(bar)
	if b.sma.IsReady() {
		std := b.sma.stdDev()
		b.upper = b.middle + (std * b.stdDev)
		b.lower = b.middle - (std * b.stdDev)
	}
	return b.upper, b.middle, b.lower
}

func (b *BollingerBands) Upper() float64 {
	return b.upper
}

func (b *BollingerBands) Middle() float64 {
	return b.middle
}

func (b *BollingerBands) Lower() float64 {
	return b.lower
}

func (b *BollingerBands) IsReady() bool {
	return b.sma.IsReady()
}

func (b *BollingerBands) Value() float64 {
	return b.middle
}
