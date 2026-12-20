package indicator

type ROC struct {
	period int
	count  int
	values []float64
	idx    int
	value  float64
}

func NewROC(period int) *ROC {
	if period <= 0 {
		panic("indicator: ROC period must be positive")
	}
	return &ROC{
		period: period,
		values: make([]float64, period),
	}
}

func (r *ROC) Update(bar *Bar) float64 {
	val := bar.Close
	if r.count >= r.period {
		prevVal := r.values[r.idx]
		if prevVal != 0 {
			r.value = ((val - prevVal) / prevVal) * 100
		} else {
			r.value = 0
		}
	}

	r.values[r.idx] = val
	r.idx++
	if r.idx == r.period {
		r.idx = 0
	}
	if r.count <= r.period {
		r.count++
	}
	return r.value
}

func (r *ROC) Value() float64 {
	return r.value
}

func (r *ROC) IsReady() bool {
	return r.count > r.period
}
