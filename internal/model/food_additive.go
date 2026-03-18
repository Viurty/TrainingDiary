package model

type FoodAdditive struct {
	ID          int64  `json:"id" db:"id"`
	NutritionID int64  `json:"nutrition_id" db:"nutrition_id"`
	Name        string `json:"name" db:"name"`
	Dose        int64  `json:"dose" db:"dose"`
	Unit        string `json:"unit" db:"unit"`
}
