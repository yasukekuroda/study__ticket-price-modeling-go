package customer

import "github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"

// Customer represents a movie theater customer
type Customer struct {
	Age                   *Age
	CinemaCitizenCategory category.CinemaCitizenCategory
	DisabilityCategory    category.DisabilityCategory
	SchoolCategory        category.SchoolCategory
}

// NewCustomer creates a new Customer
func NewCustomer(
	age *Age,
	cinemaCitizenCategory category.CinemaCitizenCategory,
	disabilityCategory category.DisabilityCategory,
	schoolCategory category.SchoolCategory,
) *Customer {
	return &Customer{
		Age:                   age,
		CinemaCitizenCategory: cinemaCitizenCategory,
		DisabilityCategory:    disabilityCategory,
		SchoolCategory:        schoolCategory,
	}
}
