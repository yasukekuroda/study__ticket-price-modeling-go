package implementation

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// UniversityStudentPlan is the university/vocational school student plan
type UniversityStudentPlan struct{}

// PlanName returns the name of the plan
func (usp *UniversityStudentPlan) PlanName() string {
	return "学生（大・専）"
}

// IsAvailable checks if the plan is available for the customer
func (usp *UniversityStudentPlan) IsAvailable(c *customer.Customer) bool {
	if c.SchoolCategory == category.SchoolCategoryUniversity {
		return true
	}
	if c.SchoolCategory == category.SchoolCategoryVocationalSchool {
		return true
	}
	if c.SchoolCategory == category.SchoolCategoryGraduateSchool {
		return true
	}
	return false
}

// Price returns the price for the plan
func (usp *UniversityStudentPlan) Price(cd *date.CinemaDate) (*pricing.Price, error) {
	if cd.IsCinemaDay() {
		return pricing.NewPrice(1300)
	}
	return pricing.NewPrice(1500)
}
