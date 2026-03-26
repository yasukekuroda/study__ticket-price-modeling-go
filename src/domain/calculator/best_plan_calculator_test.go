package calculator

import (
	"testing"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"time"
)

func TestBestPlanCalculator(t *testing.T) {
	tests := []struct {
		name               string
		age                int
		cinemaCitizenCat   category.CinemaCitizenCategory
		disabilityCat      category.DisabilityCategory
		schoolCat          category.SchoolCategory
		time               time.Time
		expectedPlanName   string
	}{
		{
			name:             "15歳の非会員が平日19時59分までに映画を見る場合、一般料金になる",
			age:              15,
			cinemaCitizenCat: category.CinemaCitizenCategoryGuest,
			disabilityCat:    category.DisabilityCategoryNone,
			schoolCat:        category.SchoolCategoryNone,
			time:             time.Date(2025, 9, 1, 19, 59, 59, 0, time.UTC),
			expectedPlanName: "一般",
		},
		{
			name:             "80歳の非会員が平日に映画を見る場合、シニア料金になる",
			age:              80,
			cinemaCitizenCat: category.CinemaCitizenCategoryGuest,
			disabilityCat:    category.DisabilityCategoryNone,
			schoolCat:        category.SchoolCategoryNone,
			time:             time.Date(2025, 9, 2, 14, 0, 0, 0, time.UTC),
			expectedPlanName: "シニア（70才以上）",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age, _ := customer.NewAge(tt.age)
			c := customer.NewCustomer(
				age,
				tt.cinemaCitizenCat,
				tt.disabilityCat,
				tt.schoolCat,
			)
			cd := &date.CinemaDate{Time: tt.time}
			calc := &BestPlanCalculator{}
			plan, err := calc.Calculate(c, cd)
			if err != nil {
				t.Fatalf("Calculate() error = %v", err)
			}
			if got := plan.PlanName(); got != tt.expectedPlanName {
				t.Errorf("PlanName() = %s, want %s", got, tt.expectedPlanName)
			}
		})
	}
}
