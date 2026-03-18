package model

type FoodAdditiveDaily struct {
	ID               int64 `json:"id" db:"id"`
	NutritionDailyID int64 `json:"nutrition_daily_id" db:"nutrition_daily_id"`
	FoodAdditiveID   int64 `json:"food_additive_id" db:"food_additive_id"`
	Taken            int64 `json:"taken" db:"taken"`
}
