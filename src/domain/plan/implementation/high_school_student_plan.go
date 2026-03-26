package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// HighSchoolStudentPlan is the middle/high school student ticket plan
type HighSchoolStudentPlan struct{}

// PlanName returns the name of the plan
func (hsp *HighSchoolStudentPlan) PlanName() string {
	return "中・高校生"
}

// IsAvailable checks if the plan is available for the customer
func (hsp *HighSchoolStudentPlan) IsAvailable(c *customer.Customer) bool {
	if c.SchoolCategory == category.SchoolCategoryJuniorHighSchool {
		return true
	}
	if c.SchoolCategory == category.SchoolCategorySeniorHighSchool {
		return true
	}
	return false
}

// Price returns the price for the plan
func (hsp *HighSchoolStudentPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	return pricing.NewPrice(1000)
}
