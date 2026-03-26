package customer

import "fmt"

const (
	MinimumAge = 0
	MaximumAge = 200
)

// Age represents the age of a customer
type Age struct {
	Value int
}

// NewAge creates a new Age with validation
func NewAge(value int) (*Age, error) {
	if value < MinimumAge {
		return nil, fmt.Errorf("age must be at least %d", MinimumAge)
	}
	if value > MaximumAge {
		return nil, fmt.Errorf("age must be at most %d", MaximumAge)
	}
	return &Age{Value: value}, nil
}
