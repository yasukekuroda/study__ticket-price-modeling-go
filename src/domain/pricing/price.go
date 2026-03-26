package pricing

import "fmt"

const (
	MinimumPrice = 0
	MaximumPrice = 1_000_000
)

// Price represents a ticket price
type Price struct {
	Value int
}

// NewPrice creates a new Price with validation
func NewPrice(value int) (*Price, error) {
	if value < MinimumPrice {
		return nil, fmt.Errorf("price must be at least %d", MinimumPrice)
	}
	if value > MaximumPrice {
		return nil, fmt.Errorf("price must be at most %d", MaximumPrice)
	}
	return &Price{Value: value}, nil
}
