package model

type Nutrition struct {
	ID           int64 `json:"id" db:"id"`
	UserID       int64 `json:"user_id" db:"user_id"`
	Kkal         int64 `json:"kkal" db:"kkal"`
	Protein      int64 `json:"protein" db:"protein"`
	Carbohydrate int64 `json:"carbohydrate" db:"carbohydrate"`
	Fat          int64 `json:"fat" db:"fat"`
}
