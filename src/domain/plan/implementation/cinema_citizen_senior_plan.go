package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// CinemaCitizenSeniorPlan is the cinema citizen senior (60+) plan
type CinemaCitizenSeniorPlan struct{}

const cinemaCitizenSeniorMinimumAge = 60

// PlanName returns the name of the plan
func (ccsp *CinemaCitizenSeniorPlan) PlanName() string {
	return "シネマシティズン（60才以上）"
}

// IsAvailable checks if the plan is available for the customer
func (ccsp *CinemaCitizenSeniorPlan) IsAvailable(c *customer.Customer) bool {
	if c.Age.Value < cinemaCitizenSeniorMinimumAge {
		return false
	}
	if c.CinemaCitizenCategory != category.CinemaCitizenCategoryMember {
		return false
	}
	return true
}

// Price returns the price for the plan
func (ccsp *CinemaCitizenSeniorPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	return pricing.NewPrice(1000)
}
