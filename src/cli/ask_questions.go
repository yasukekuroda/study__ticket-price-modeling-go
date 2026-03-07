package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer"
	"github.com/yasukekuroda/study__ticket-price-modeling-go/src/domain/customer/category"
)

// AskQuestions prompts the user for their information
func AskQuestions() (*customer.Customer, error) {
	reader := bufio.NewReader(os.Stdin)

	// Ask for age
	fmt.Printf("年齢を入力してください(%d-%d): ", customer.MinimumAge, customer.MaximumAge)
	ageStr, _ := reader.ReadString('\n')
	ageStr = strings.TrimSpace(ageStr)
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		return nil, fmt.Errorf("年齢は数値で入力してください: %w", err)
	}
	ageObj, err := customer.NewAge(age)
	if err != nil {
		return nil, err
	}

	// Ask for cinema citizen category
	fmt.Println("シネマ会員ですか?")
	fmt.Println("1. No (ゲスト)")
	fmt.Println("2. Yes (会員)")
	fmt.Print("選択 (1-2): ")
	cinemaCitizenStr, _ := reader.ReadString('\n')
	cinemaCitizenStr = strings.TrimSpace(cinemaCitizenStr)
	cinemaCitizenChoice, err := strconv.Atoi(cinemaCitizenStr)
	if err != nil {
		return nil, fmt.Errorf("選択は数値で入力してください: %w", err)
	}
	var cinemaCitizenCategory category.CinemaCitizenCategory
	if cinemaCitizenChoice == 1 {
		cinemaCitizenCategory = category.CinemaCitizenCategoryGuest
	} else if cinemaCitizenChoice == 2 {
		cinemaCitizenCategory = category.CinemaCitizenCategoryMember
	} else {
		return nil, fmt.Errorf("1または2を選択してください")
	}

	// Ask for disability category
	fmt.Println("障害者割引対象ですか?")
	fmt.Println("1. No")
	fmt.Println("2. Yes")
	fmt.Print("選択 (1-2): ")
	disabilityStr, _ := reader.ReadString('\n')
	disabilityStr = strings.TrimSpace(disabilityStr)
	disabilityChoice, err := strconv.Atoi(disabilityStr)
	if err != nil {
		return nil, fmt.Errorf("選択は数値で入力してください: %w", err)
	}
	var disabilityCategory category.DisabilityCategory
	if disabilityChoice == 1 {
		disabilityCategory = category.DisabilityCategoryNone
	} else if disabilityChoice == 2 {
		disabilityCategory = category.DisabilityCategoryHandicapped
	} else {
		return nil, fmt.Errorf("1または2を選択してください")
	}

	// Ask for school category
	fmt.Println("学校属性を選択してください:")
	fmt.Println("1. 該当なし")
	fmt.Println("2. 中学校")
	fmt.Println("3. 高校")
	fmt.Println("4. 専門学校")
	fmt.Println("5. 大学")
	fmt.Println("6. 大学院")
	fmt.Print("選択 (1-6): ")
	schoolStr, _ := reader.ReadString('\n')
	schoolStr = strings.TrimSpace(schoolStr)
	schoolChoice, err := strconv.Atoi(schoolStr)
	if err != nil {
		return nil, fmt.Errorf("選択は数値で入力してください: %w", err)
	}
	var schoolCategory category.SchoolCategory
	switch schoolChoice {
	case 1:
		schoolCategory = category.SchoolCategoryNone
	case 2:
		schoolCategory = category.SchoolCategoryJuniorHighSchool
	case 3:
		schoolCategory = category.SchoolCategorySeniorHighSchool
	case 4:
		schoolCategory = category.SchoolCategoryVocationalSchool
	case 5:
		schoolCategory = category.SchoolCategoryUniversity
	case 6:
		schoolCategory = category.SchoolCategoryGraduateSchool
	default:
		return nil, fmt.Errorf("1から6の間で選択してください")
	}

	return customer.NewCustomer(ageObj, cinemaCitizenCategory, disabilityCategory, schoolCategory), nil
}
