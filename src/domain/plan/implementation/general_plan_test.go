package implementation

import (
	"testing"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"time"
)

func TestGeneralPlanPrice(t *testing.T) {
	tests := []struct {
		name         string
		time         time.Time
		expectedPrice int
	}{
		{
			name:          "平日の19時59分までは一般料金",
			time:          time.Date(2024, 3, 15, 19, 0, 0, 0, time.UTC),
			expectedPrice: 2000,
		},
		{
			name:          "シネマの日（1日）は割引料金",
			time:          time.Date(2024, 3, 1, 19, 0, 0, 0, time.UTC),
			expectedPrice: 1300,
		},
		{
			name:          "20時以降の上映は深夜料金",
			time:          time.Date(2024, 3, 15, 20, 0, 0, 0, time.UTC),
			expectedPrice: 1500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gp := &GeneralPlan{}
			cd := &date.CinemaDate{Time: tt.time}
			price, err := gp.Price(cd)
			if err != nil {
				t.Fatalf("Price() error = %v", err)
			}
			if price.Value != tt.expectedPrice {
				t.Errorf("Price() = %d, want %d", price.Value, tt.expectedPrice)
			}
		})
	}
}

func TestSeniorPlanAvailability(t *testing.T) {
	tests := []struct {
		name      string
		age       int
		available bool
	}{
		{
			name:      "70歳以上はシニア料金適用",
			age:       70,
			available: true,
		},
		{
			name:      "69歳はシニア料金非適用",
			age:       69,
			available: false,
		},
		{
			name:      "80歳はシニア料金適用",
			age:       80,
			available: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sp := &SeniorPlan{}
			age, _ := customer.NewAge(tt.age)
			c := customer.NewCustomer(
				age,
				category.CinemaCitizenCategoryGuest,
				category.DisabilityCategoryNone,
				category.SchoolCategoryNone,
			)
			if got := sp.IsAvailable(c); got != tt.available {
				t.Errorf("IsAvailable() = %v, want %v", got, tt.available)
			}
		})
	}
}

func TestHighSchoolStudentPlanAvailability(t *testing.T) {
	tests := []struct {
		name           string
		schoolCategory category.SchoolCategory
		available      bool
	}{
		{
			name:           "中学生は高校生料金適用",
			schoolCategory: category.SchoolCategoryJuniorHighSchool,
			available:      true,
		},
		{
			name:           "高校生は高校生料金適用",
			schoolCategory: category.SchoolCategorySeniorHighSchool,
			available:      true,
		},
		{
			name:           "学生でない場合は非適用",
			schoolCategory: category.SchoolCategoryNone,
			available:      false,
		},
		{
			name:           "大学生は高校生料金非適用",
			schoolCategory: category.SchoolCategoryUniversity,
			available:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hsp := &HighSchoolStudentPlan{}
			age, _ := customer.NewAge(16)
			c := customer.NewCustomer(
				age,
				category.CinemaCitizenCategoryGuest,
				category.DisabilityCategoryNone,
				tt.schoolCategory,
			)
			if got := hsp.IsAvailable(c); got != tt.available {
				t.Errorf("IsAvailable() = %v, want %v", got, tt.available)
			}
		})
	}
}

func TestInfantAndElementarySchoolStudentPlanAvailability(t *testing.T) {
	tests := []struct {
		name      string
		age       int
		available bool
	}{
		{
			name:      "3歳は適用",
			age:       3,
			available: true,
		},
		{
			name:      "2歳は非適用",
			age:       2,
			available: false,
		},
		{
			name:      "12歳は適用",
			age:       12,
			available: true,
		},
		{
			name:      "13歳は非適用",
			age:       13,
			available: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iesp := &InfantAndElementarySchoolStudentPlan{}
			age, _ := customer.NewAge(tt.age)
			c := customer.NewCustomer(
				age,
				category.CinemaCitizenCategoryGuest,
				category.DisabilityCategoryNone,
				category.SchoolCategoryNone,
			)
			if got := iesp.IsAvailable(c); got != tt.available {
				t.Errorf("IsAvailable() = %v, want %v", got, tt.available)
			}
		})
	}
}
