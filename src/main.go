package main

import (
	"fmt"
	"log"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/cli"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/calculator"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/date"
)

func main() {
	customer, err := cli.AskQuestions()
	if err != nil {
		log.Fatalf("エラー: %v", err)
	}

	cinemaDate := date.NewCinemaDate()

	calc := &calculator.BestPlanCalculator{}
	bestPlan, err := calc.Calculate(customer, cinemaDate)
	if err != nil {
		log.Fatalf("エラー: %v", err)
	}

	price, err := bestPlan.Price(cinemaDate)
	if err != nil {
		log.Fatalf("エラー: %v", err)
	}

	fmt.Printf("最適なプランは「%s」です。\n", bestPlan.PlanName())
	fmt.Printf("現在日時は%s で、料金は%d円です。\n",
		cinemaDate.Format("2006-01-02 15:04:05"),
		price.Value,
	)
}
