package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// InfantAndElementarySchoolStudentPlan is the infant (3+) and elementary school student plan
type InfantAndElementarySchoolStudentPlan struct{}

const (
	infantMinimumAge = 3
	infantMaximumAge = 12
)

// PlanName returns the name of the plan
func (iesp *InfantAndElementarySchoolStudentPlan) PlanName() string {
	return "幼児（3才以上）・小学生"
}

// IsAvailable checks if the plan is available for the customer
func (iesp *InfantAndElementarySchoolStudentPlan) IsAvailable(c *customer.Customer) bool {
	if c.Age.Value < infantMinimumAge {
		return false
	}
	if c.Age.Value > infantMaximumAge {
		return false
	}
	return true
}

// Price returns the price for the plan
func (iesp *InfantAndElementarySchoolStudentPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	return pricing.NewPrice(1000)
}
