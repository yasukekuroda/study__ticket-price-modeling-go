package core

import (
	"fmt"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
)

// Plans is a collection of plans
type Plans struct {
	plans []Plan
}

// NewPlans creates a new Plans collection
func NewPlans(plans []Plan) *Plans {
	return &Plans{plans: plans}
}

// Count returns the number of plans
func (p *Plans) Count() int {
	return len(p.plans)
}

// AvailablePlans returns plans available for the customer
func (p *Plans) AvailablePlans(customer *customer.Customer) *Plans {
	var availablePlans []Plan
	for _, plan := range p.plans {
		if plan.IsAvailable(customer) {
			availablePlans = append(availablePlans, plan)
		}
	}
	return NewPlans(availablePlans)
}

// BestPricePlan returns the plan with the best (lowest) price
func (p *Plans) BestPricePlan(cinemaDate *date.CinemaDate) (Plan, error) {
	if len(p.plans) == 0 {
		return nil, fmt.Errorf("no plans available")
	}

	bestPlan := p.plans[0]
	bestPrice, err := bestPlan.Price(cinemaDate)
	if err != nil {
		return nil, err
	}

	for i := 1; i < len(p.plans); i++ {
		currentPlan := p.plans[i]
		currentPrice, err := currentPlan.Price(cinemaDate)
		if err != nil {
			return nil, err
		}
		if currentPrice.Value < bestPrice.Value {
			bestPlan = currentPlan
			bestPrice = currentPrice
		}
	}

	return bestPlan, nil
}
