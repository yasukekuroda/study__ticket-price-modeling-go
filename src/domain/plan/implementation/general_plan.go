package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// GeneralPlan is the general ticket plan
type GeneralPlan struct{}

// PlanName returns the name of the plan
func (gp *GeneralPlan) PlanName() string {
	return "一般"
}

// IsAvailable checks if the plan is available for the customer
func (gp *GeneralPlan) IsAvailable(c *customer.Customer) bool {
	return true
}

// Price returns the price for the plan
func (gp *GeneralPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	if cd.IsCinemaDay() {
		return pricing.NewPrice(1300)
	}
	if cd.IsLateShow() {
		return pricing.NewPrice(1500)
	}
	return pricing.NewPrice(2000)
}
