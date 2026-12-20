# indicators

A lightweight, streaming-friendly Go library of technical analysis indicators for financial time-series data. All indicators implement a common `Indicator` interface and are designed to be updated bar-by-bar with minimal memory overhead.

## Features

- Pure Go, zero external dependencies
- Streaming `Update(bar)` API — feed one bar at a time
- Uniform `Indicator` interface (`Update`, `Value`, `IsReady`)
- Validated against [TA-Lib](https://github.com/TA-Lib/ta-lib-python) reference outputs

## Installation

```bash
go get github.com/marcuspeh/indicators-go
```

Requires Go 1.23.2 or later.

## Quick Start

```go
package main

import (
    "fmt"
    "time"
    "github.com/marcuspeh/indicators-go"
)

func main() {
    bar := &indicator.Bar{
        Symbol:    "AAPL",
        Timestamp: time.Now(),
        Open:      100,
        High:      105,
        Low:       99,
        Close:     104,
        Volume:    1000,
    }

    sma := indicator.NewSMA(14)
    fmt.Println("SMA value:", sma.Update(bar))
    fmt.Println("SMA ready:", sma.IsReady())
}
```

## The `Bar` Model

Every indicator consumes a `Bar` struct:

```go
type Bar struct {
    Symbol    string
    Timestamp time.Time
    Open      float64
    High      float64
    Low       float64
    Close     float64
    Volume    float64
}
```

## The `Indicator` Interface

```go
type Indicator interface {
    Update(bar *Bar) float64
    Value() float64
    IsReady() bool
}
```

`Update` ingests the next bar and returns the latest computed value. `IsReady` returns `true` once the indicator has accumulated enough data to produce a meaningful output.

The `Indicator` interface covers single-value indicators: `SMA`, `EMA`, `RSI`, `MACD`, `ATR`, `OBV`, and `ROC`. `BollingerBands` and `MinMax` return multiple values from `Update` and do not implement `Indicator`.

## Indicators

| Indicator       | Constructor                                                     | Update signature                                  | Notes                                                             |
| --------------- | --------------------------------------------------------------- | ------------------------------------------------- | ----------------------------------------------------------------- |
| SMA             | `NewSMA(period int) *SMA`                                       | `Update(bar *Bar) float64`                        | Simple Moving Average                                             |
| EMA             | `NewEMA(period int) *EMA`                                       | `Update(bar *Bar) float64`                        | Exponential Moving Average                                        |
| RSI             | `NewRSI(period int) *RSI`                                       | `Update(bar *Bar) float64`                        | Relative Strength Index (Wilder's)                                |
| MACD            | `NewMACD(fast, slow, signal int) *MACD`                         | `Update(bar *Bar) float64`                        | Also exposes `Signal()` and `Histogram()`                         |
| Bollinger Bands | `NewBollingerBands(period int, stdDev float64) *BollingerBands` | `Update(bar *Bar) (upper, middle, lower float64)` | Not an `Indicator`; also exposes `Upper()`, `Middle()`, `Lower()` |
| ATR             | `NewATR(period int) *ATR`                                       | `Update(bar *Bar) float64`                        | Average True Range                                                |
| OBV             | `NewOBV() *OBV`                                                 | `Update(bar *Bar) float64`                        | On-Balance Volume                                                 |
| ROC             | `NewROC(period int) *ROC`                                       | `Update(bar *Bar) float64`                        | Rate of Change (%)                                                |
| MinMax          | `NewMinMax(period int) *MinMax`                                 | `Update(bar *Bar) (min, max float64)`             | Not an `Indicator`; also exposes `Min()`, `Max()`                 |

### Examples

```go
// MACD
macd := indicator.NewMACD(12, 26, 9)
macd.Update(bar)
fmt.Println(macd.Value(), macd.Signal(), macd.Histogram())

// Bollinger Bands
bb := indicator.NewBollingerBands(20, 2.0)
upper, middle, lower := bb.Update(bar)
fmt.Println(upper, middle, lower)

// ATR
atr := indicator.NewATR(14)
atr.Update(bar)
fmt.Println(atr.Value())
```

## Testing

The package includes validation tests that cross-check each Go implementation against TA-Lib's reference output. To run them:

```bash
pip install numpy pandas TA-Lib
go test ./...
```

The tests invoke `talib_reference.py` as a subprocess to compute the expected values.

## License

MIT — see [LICENSE](LICENSE).
