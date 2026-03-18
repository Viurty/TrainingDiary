package repository

import (
	"context"
	"tgbot/internal/model"

	"github.com/jmoiron/sqlx"
)

func (d *DBX) CreateFoodAdditiveDaily(ctx context.Context, additiveDaily model.FoodAdditiveDaily) (int64, error) {
	var id int64
	err := sqlx.GetContext(ctx, d.queryer(), &id,
		"INSERT INTO food_additives_daily (nutrition_daily_id, food_additive_id,  taken) VALUES ($1, $2, $3) RETURNING id",
		additiveDaily.NutritionDailyID, additiveDaily.FoodAdditiveID, additiveDaily.Taken)
	return id, err
}

func (d *DBX) ReadAllFoodAdditivesDailyByNutritionId(ctx context.Context, nutritionID int64) ([]model.FoodAdditiveDaily, error) {
	var additivesDaily []model.FoodAdditiveDaily

	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&additivesDaily,
		`SELECT * FROM food_additives_daily WHERE nutrition_daily_id = $1`,
		nutritionID,
	)

	return additivesDaily, err
}

func (d *DBX) ReadFoodAdditiveDailyByNutritionDailyIDAndFoodAdditiveID(
	ctx context.Context,
	nutritionDailyID int64,
	foodAdditiveID int64,
) (model.FoodAdditiveDaily, error) {
	var additiveDaily model.FoodAdditiveDaily
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&additiveDaily,
		"SELECT * FROM food_additives_daily WHERE nutrition_daily_id=$1 AND food_additive_id=$2",
		nutritionDailyID,
		foodAdditiveID,
	)
	return additiveDaily, err
}

func (d *DBX) AddFoodAdditiveDailyTaken(ctx context.Context, id int64, taken int64) error {
	_, err := d.execer().ExecContext(
		ctx,
		"UPDATE food_additives_daily SET taken = taken + $2 WHERE id=$1",
		id,
		taken,
	)
	return err
}
