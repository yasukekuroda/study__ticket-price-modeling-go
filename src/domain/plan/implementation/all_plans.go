package implementation

import "github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/plan/core"

// AllPlans returns the Plans collection with all available plans
func AllPlans() *core.Plans {
	plans := []core.Plan{
		&CinemaCitizenPlan{},
		&CinemaCitizenSeniorPlan{},
		&GeneralPlan{},
		&SeniorPlan{},
		&UniversityStudentPlan{},
		&HighSchoolStudentPlan{},
		&InfantAndElementarySchoolStudentPlan{},
		&DisabilityPlan{},
		&DisabilityUnderHighSchoolStudentPlan{},
	}
	return core.NewPlans(plans)
}
