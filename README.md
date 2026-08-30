# indicators

A lightweight, streaming-friendly Go library of technical analysis indicators for financial time-series data. All indicators implement a common `Indicator` interface and are designed to be updated bar-by-bar with minimal memory overhead.

## Features

- Pure Go, zero external dependencies
- Streaming `Update(bar)` API — feed one bar at a time
- Uniform `Indicator` interface (`Update`, `Value`, `IsReady`)
- Validated against [TA-Lib](https://github.com/mraledman/talib) reference outputs

## Installation

```bash
go get github.com/marcuspeh/live_algo/go_utils/indicators
```

Requires Go 1.23.2 or later.

## Quick Start

```go
package main

import (
    "fmt"
    "time"
    "github.com/marcuspeh/live_algo/go_utils/indicators"
)

func main() {
    bar := &indicators.Bar{
        Symbol:    "AAPL",
        Timestamp: time.Now(),
        Open:      100,
        High:      105,
        Low:       99,
        Close:     104,
        Volume:    1000,
    }

    sma := indicators.NewSMA(14)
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

## Indicators

| Indicator      | Constructor                                                | Notes                                    |
| -------------- | ---------------------------------------------------------- | ---------------------------------------- |
| SMA            | `NewSMA(period int) *SMA`                                  | Simple Moving Average                    |
| EMA            | `NewEMA(period int) *EMA`                                  | Exponential Moving Average               |
| RSI            | `NewRSI(period int) *RSI`                                  | Relative Strength Index (Wilder's)       |
| MACD           | `NewMACD(fast, slow, signal int) *MACD`                    | Also exposes `Signal()` and `Histogram()`|
| Bollinger Bands| `NewBollingerBands(period int, stdDev float64) *BollingerBands` | Exposes `Upper()`, `Middle()`, `Lower()` |
| ATR            | `NewATR(period int) *ATR`                                  | Average True Range                       |
| OBV            | `NewOBV() *OBV`                                            | On-Balance Volume                        |
| ROC            | `NewROC(period int) *ROC`                                  | Rate of Change (%)                       |
| MinMax         | `NewMinMax(period int) *MinMax`                            | Rolling min/max via `Min()` and `Max()`  |

### Examples

```go
// MACD
macd := indicators.NewMACD(12, 26, 9)
macd.Update(bar)
fmt.Println(macd.Value(), macd.Signal(), macd.Histogram())

// Bollinger Bands
bb := indicators.NewBollingerBands(20, 2.0)
bb.Update(bar)
fmt.Println(bb.Upper(), bb.Middle(), bb.Lower())

// ATR
atr := indicators.NewATR(14)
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

MIT (or your preferred license — adjust as needed).