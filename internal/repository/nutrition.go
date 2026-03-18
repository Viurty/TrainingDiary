package repository

import (
	"context"
	"tgbot/internal/model"

	"github.com/jmoiron/sqlx"
)

func (d *DBX) CreateNutrition(ctx context.Context, nutrition model.Nutrition) (int64, error) {
	var id int64
	err := sqlx.GetContext(ctx, d.queryer(), &id,
		"INSERT INTO nutritions (user_id, kkal,  protein, carbohydrate, fat) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		nutrition.UserID, nutrition.Kkal, nutrition.Protein, nutrition.Carbohydrate, nutrition.Fat)
	return id, err
}

func (d *DBX) ReadNutrition(ctx context.Context, id int64) (model.Nutrition, error) {
	var nutrition model.Nutrition
	err := sqlx.GetContext(ctx, d.queryer(), &nutrition, "SELECT * FROM nutritions WHERE id=$1", id)
	return nutrition, err
}

func (d *DBX) ReadLatestNutritionByUserID(ctx context.Context, userID int64) (model.Nutrition, error) {
	var nutrition model.Nutrition
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&nutrition,
		"SELECT * FROM nutritions WHERE user_id=$1 ORDER BY id DESC LIMIT 1",
		userID,
	)
	return nutrition, err
}
