package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// SeniorPlan is the senior (70 years or older) ticket plan
type SeniorPlan struct{}

const seniorMinimumAge = 70

// PlanName returns the name of the plan
func (sp *SeniorPlan) PlanName() string {
	return "シニア（70才以上）"
}

// IsAvailable checks if the plan is available for the customer
func (sp *SeniorPlan) IsAvailable(c *customer.Customer) bool {
	return c.Age.Value >= seniorMinimumAge
}

// Price returns the price for the plan
func (sp *SeniorPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	return pricing.NewPrice(1300)
}
