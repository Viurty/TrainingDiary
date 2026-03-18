package repository

import (
	"context"
	"tgbot/internal/model"

	"time"

	"github.com/jmoiron/sqlx"
)

func (d *DBX) CreateNutritionDaily(ctx context.Context, nutritionDaily model.NutritionDaily) (int64, error) {
	var id int64
	err := sqlx.GetContext(ctx, d.queryer(), &id,
		"INSERT INTO nutritions_daily (nutrition_id, kkal,  protein, carbohydrate, fat, date) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		nutritionDaily.NutritionID, nutritionDaily.Kkal, nutritionDaily.Protein, nutritionDaily.Carbohydrate, nutritionDaily.Fat, nutritionDaily.Date)
	return id, err
}

func (d *DBX) ReadNutritionDaily(ctx context.Context, id int64) (model.NutritionDaily, error) {
	var nutritionDaily model.NutritionDaily
	err := sqlx.GetContext(ctx, d.queryer(), &nutritionDaily, "SELECT * FROM nutritions_daily WHERE id=$1", id)
	return nutritionDaily, err
}

func (d *DBX) ReadNutritionDailyByNutritionIDAndDate(ctx context.Context, nutritionID int64, date time.Time) (model.NutritionDaily, error) {
	var nutritionDaily model.NutritionDaily
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&nutritionDaily,
		"SELECT * FROM nutritions_daily WHERE nutrition_id=$1 AND date=$2",
		nutritionID,
		date,
	)
	return nutritionDaily, err
}

func (d *DBX) AddNutritionDailyIntake(ctx context.Context, id int64, kkal int64, protein int64, carbohydrate int64, fat int64) error {
	_, err := d.execer().ExecContext(
		ctx,
		"UPDATE nutritions_daily SET kkal = kkal + $2, protein = protein + $3, carbohydrate = carbohydrate + $4, fat = fat + $5 WHERE id=$1",
		id,
		kkal,
		protein,
		carbohydrate,
		fat,
	)
	return err
}
