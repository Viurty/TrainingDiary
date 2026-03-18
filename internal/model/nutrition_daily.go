package model

import "time"

type NutritionDaily struct {
	ID           int64     `json:"id" db:"id"`
	NutritionID  int64     `json:"nutrition_id" db:"nutrition_id"`
	Kkal         int64     `json:"kkal" db:"kkal"`
	Protein      int64     `json:"protein" db:"protein"`
	Carbohydrate int64     `json:"carbohydrate" db:"carbohydrate"`
	Fat          int64     `json:"fat" db:"fat"`
	Date         time.Time `json:"date" db:"date"`
}
