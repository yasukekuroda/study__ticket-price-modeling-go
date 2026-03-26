package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// CinemaCitizenPlan is the cinema citizen member plan
type CinemaCitizenPlan struct{}

const cinemaCitizenMaximumAge = 59

// PlanName returns the name of the plan
func (ccp *CinemaCitizenPlan) PlanName() string {
	return "シネマシティズン"
}

// IsAvailable checks if the plan is available for the customer
func (ccp *CinemaCitizenPlan) IsAvailable(c *customer.Customer) bool {
	if c.Age.Value > cinemaCitizenMaximumAge {
		return false
	}
	if c.CinemaCitizenCategory != category.CinemaCitizenCategoryMember {
		return false
	}
	return true
}

// Price returns the price for the plan
func (ccp *CinemaCitizenPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	if cd.IsWeekday() {
		return pricing.NewPrice(1000)
	}
	if cd.IsLateShow() {
		return pricing.NewPrice(1000)
	}
	if cd.IsCinemaDay() {
		return pricing.NewPrice(1300)
	}
	return pricing.NewPrice(1300)
}
