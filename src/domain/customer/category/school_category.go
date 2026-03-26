package category

type SchoolCategory string

const (
	SchoolCategoryJuniorHighSchool SchoolCategory = "中学校"
	SchoolCategorySeniorHighSchool SchoolCategory = "高校"
	SchoolCategoryVocationalSchool SchoolCategory = "専門学校"
	SchoolCategoryUniversity       SchoolCategory = "大学"
	SchoolCategoryGraduateSchool   SchoolCategory = "大学院"
	SchoolCategoryNone             SchoolCategory = "該当なし"
)
