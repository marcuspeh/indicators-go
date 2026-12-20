package indicator

type MinMax struct {
	period int
	count  int
	values []float64
	idx    int
	min    float64
	max    float64
}

func NewMinMax(period int) *MinMax {
	if period <= 0 {
		panic("indicator: MinMax period must be positive")
	}
	return &MinMax{
		period: period,
		values: make([]float64, period),
	}
}

func (m *MinMax) Update(bar *Bar) (float64, float64) {
	m.values[m.idx] = bar.Close
	m.idx++
	if m.idx == m.period {
		m.idx = 0
	}

	if m.count < m.period {
		m.count++
	}

	if m.count == m.period {
		minVal := m.values[0]
		maxVal := m.values[0]
		for _, v := range m.values[1:] {
			if v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
		}
		m.min = minVal
		m.max = maxVal
	}
	return m.min, m.max
}

func (m *MinMax) Min() float64 {
	return m.min
}

func (m *MinMax) Max() float64 {
	return m.max
}

func (m *MinMax) IsReady() bool {
	return m.count >= m.period
}

func (m *MinMax) Value() float64 {
	return m.min
}
