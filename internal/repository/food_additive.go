package repository

import (
	"context"
	"tgbot/internal/model"

	"github.com/jmoiron/sqlx"
)

func (d *DBX) CreateFoodAdditives(ctx context.Context, additive model.FoodAdditive) (int64, error) {
	var id int64
	err := sqlx.GetContext(ctx, d.queryer(), &id,
		"INSERT INTO food_additives (nutrition_id, name, dose, unit) VALUES ($1, $2, $3, $4) RETURNING id",
		additive.NutritionID, additive.Name, additive.Dose, additive.Unit)
	return id, err
}

func (d *DBX) ReadAllFoodAdditivesByNutritionId(ctx context.Context, nutritionID int64) ([]model.FoodAdditive, error) {
	var additives []model.FoodAdditive

	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&additives,
		`SELECT * FROM food_additives WHERE nutrition_id = $1`,
		nutritionID,
	)

	return additives, err
}
