package customer

import (
	"testing"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
)

func TestCustomerNew(t *testing.T) {
	age, _ := NewAge(25)

	tests := []struct {
		name                  string
		age                   *Age
		cinemaCitizenCategory category.CinemaCitizenCategory
		disabilityCategory    category.DisabilityCategory
		schoolCategory        category.SchoolCategory
	}{
		{
			name:                  "Customerのインスタンス生成に成功する",
			age:                   age,
			cinemaCitizenCategory: category.CinemaCitizenCategoryMember,
			disabilityCategory:    category.DisabilityCategoryNone,
			schoolCategory:        category.SchoolCategoryNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewCustomer(
				tt.age,
				tt.cinemaCitizenCategory,
				tt.disabilityCategory,
				tt.schoolCategory,
			)
			if got == nil {
				t.Errorf("NewCustomer() = nil, want Customer instance")
			}
			if got.Age != tt.age {
				t.Errorf("NewCustomer().Age = %v, want %v", got.Age, tt.age)
			}
		})
	}
}
