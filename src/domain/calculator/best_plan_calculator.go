package calculator

import (
	"fmt"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/plan/core"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/plan/implementation"
)

// BestPlanCalculator calculates the best plan for a customer
type BestPlanCalculator struct{}

// Calculate returns the best (cheapest) plan for the customer
func (bpc *BestPlanCalculator) Calculate(c *customer.Customer, cd *date.CinemaDate) (core.Plan, error) {
	allPlans := getAllPlans()
	availablePlans := allPlans.AvailablePlans(c)

	if availablePlans.Count() == 0 {
		return nil, fmt.Errorf("利用できるプランがありません")
	}

	return availablePlans.BestPricePlan(cd)
}

// getAllPlans returns all available plans
func getAllPlans() *core.Plans {
	plans := []core.Plan{
		&implementation.CinemaCitizenPlan{},
		&implementation.CinemaCitizenSeniorPlan{},
		&implementation.GeneralPlan{},
		&implementation.SeniorPlan{},
		&implementation.UniversityStudentPlan{},
		&implementation.HighSchoolStudentPlan{},
		&implementation.InfantAndElementarySchoolStudentPlan{},
		&implementation.DisabilityPlan{},
		&implementation.DisabilityUnderHighSchoolStudentPlan{},
	}
	return core.NewPlans(plans)
}
