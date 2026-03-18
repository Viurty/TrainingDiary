package repository

import (
	"context"
	"tgbot/internal/model"

	"github.com/jmoiron/sqlx"
)

func (d *DBX) CreateUser(ctx context.Context, user model.User) (int64, error) {
	var id int64
	err := sqlx.GetContext(ctx, d.queryer(), &id,
		"INSERT INTO users (name, height, weight) VALUES ($1, $2, $3) RETURNING id",
		user.Name, user.Height, user.Weight)
	return id, err
}

func (d *DBX) ReadUser(ctx context.Context, id int64) (model.User, error) {
	var user model.User
	err := sqlx.GetContext(ctx, d.queryer(), &user, "SELECT * FROM users WHERE id=$1", id)
	return user, err
}

func (d *DBX) ReadUserByName(ctx context.Context, name string) (model.User, error) {
	var user model.User
	err := sqlx.GetContext(ctx, d.queryer(), &user, "SELECT * FROM users WHERE name=$1 LIMIT 1", name)
	return user, err
}

func (d *DBX) GetOrCreateUserByName(ctx context.Context, name string) (model.User, error) {
	var user model.User
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&user,
		`INSERT INTO users (name, height, weight)
		 VALUES ($1, 0, 0)
		 ON CONFLICT (name)
		 DO UPDATE SET name = EXCLUDED.name
		 RETURNING id, name, height, weight`,
		name,
	)
	return user, err
}
