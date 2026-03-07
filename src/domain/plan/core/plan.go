package core

import (
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/pricing"
)

// Plan is an interface for ticket pricing plans
type Plan interface {
	PlanName() string
	IsAvailable(customer *customer.Customer) bool
	Price(cinemaDate *date.CinemaDate) (*pricing.Price, error)
}
