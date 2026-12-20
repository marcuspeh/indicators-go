package indicator

type MACD struct {
	fastEMA   *EMA
	slowEMA   *EMA
	signalEMA *EMA
	fastSeed  *SMA
	macd      float64
	signal    float64
	hist      float64
	isReady   bool
}

func NewMACD(fastPeriod, slowPeriod, signalPeriod int) *MACD {
	if fastPeriod <= 0 || slowPeriod <= 0 || signalPeriod <= 0 {
		panic("indicator: MACD periods must be positive")
	}
	if fastPeriod >= slowPeriod {
		panic("indicator: MACD fastPeriod must be less than slowPeriod")
	}
	return &MACD{
		fastEMA:   NewEMA(fastPeriod),
		slowEMA:   NewEMA(slowPeriod),
		signalEMA: NewEMA(signalPeriod),
		fastSeed:  NewSMA(fastPeriod),
	}
}

func (m *MACD) Update(bar *Bar) float64 {
	slow := m.slowEMA.Update(bar)
	if !m.fastEMA.IsReady() {
		m.fastSeed.Update(bar)
		if !m.slowEMA.IsReady() {
			m.macd = 0
			return 0
		}
		// Seed the fast EMA over the same window the slow EMA finishes on.
		m.fastEMA.value = m.fastSeed.Value()
		m.fastEMA.isReady = true
		m.macd = m.fastEMA.value - slow
	} else {
		m.macd = m.fastEMA.updateValue(bar.Close) - slow
	}

	m.signal = m.signalEMA.updateValue(m.macd)
	if m.signalEMA.IsReady() {
		m.hist = m.macd - m.signal
		m.isReady = true
	}
	if !m.isReady {
		return 0
	}
	return m.macd
}

func (m *MACD) Value() float64 {
	if !m.isReady {
		return 0
	}
	return m.macd
}

func (m *MACD) Signal() float64 {
	return m.signal
}

func (m *MACD) Histogram() float64 {
	return m.hist
}

func (m *MACD) IsReady() bool {
	return m.isReady
}
