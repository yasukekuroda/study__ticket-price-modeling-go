package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// DisabilityUnderHighSchoolStudentPlan is the disability ticket plan for high school students and below
type DisabilityUnderHighSchoolStudentPlan struct{}

// PlanName returns the name of the plan
func (duhsp *DisabilityUnderHighSchoolStudentPlan) PlanName() string {
	return "障がい者（高校以下）"
}

// IsAvailable checks if the plan is available for the customer
func (duhsp *DisabilityUnderHighSchoolStudentPlan) IsAvailable(c *customer.Customer) bool {
	if c.DisabilityCategory == category.DisabilityCategoryNone {
		return false
	}
	if c.SchoolCategory == category.SchoolCategoryJuniorHighSchool {
		return true
	}
	if c.SchoolCategory == category.SchoolCategorySeniorHighSchool {
		return true
	}
	return false
}

// Price returns the price for the plan
func (duhsp *DisabilityUnderHighSchoolStudentPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	return pricing.NewPrice(900)
}
