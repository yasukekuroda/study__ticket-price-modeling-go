package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// DisabilityPlan is the disability ticket plan (for students and above)
type DisabilityPlan struct{}

// PlanName returns the name of the plan
func (dp *DisabilityPlan) PlanName() string {
	return "障がい者（学生以上）"
}

// IsAvailable checks if the plan is available for the customer
func (dp *DisabilityPlan) IsAvailable(c *customer.Customer) bool {
	if c.DisabilityCategory == category.DisabilityCategoryNone {
		return false
	}
	if c.SchoolCategory == category.SchoolCategoryJuniorHighSchool {
		return false
	}
	if c.SchoolCategory == category.SchoolCategorySeniorHighSchool {
		return false
	}
	return true
}

// Price returns the price for the plan
func (dp *DisabilityPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	return pricing.NewPrice(1000)
}
