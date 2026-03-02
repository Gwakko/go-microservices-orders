package types

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// Money represents a monetary amount in cents (e.g., $12.50 = 1250).
type Money int64

func NewMoney(dollars int64, cents int64) Money {
	return Money(dollars*100 + cents)
}

func (m Money) Cents() int64     { return int64(m) }
func (m Money) Dollars() float64 { return float64(m) / 100 }
func (m Money) String() string   { return fmt.Sprintf("%.2f", m.Dollars()) }

func (m Money) Add(other Money) Money { return m + other }
func (m Money) Sub(other Money) Money { return m - other }
func (m Money) Mul(n int) Money       { return m * Money(n) }

func (m Money) IsZero() bool     { return m == 0 }
func (m Money) IsPositive() bool { return m > 0 }
func (m Money) IsNegative() bool { return m < 0 }

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *Money) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		// Try as number
		var n float64
		if err2 := json.Unmarshal(data, &n); err2 != nil {
			return fmt.Errorf("money: cannot unmarshal %s", string(data))
		}
		*m = Money(math.Round(n * 100))
		return nil
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("money: invalid format %q: %w", s, err)
	}
	*m = Money(math.Round(f * 100))
	return nil
}
