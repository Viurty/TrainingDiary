package settings

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"tgbot/internal/repository"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func StartDataBase(dsn string, ctx context.Context) *repository.DBX {
	var dbx *sqlx.DB
	var err error
	for {
		dbx, err = sqlx.ConnectContext(ctx, "pgx", dsn)
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			log.Fatalf("ошибка подключения к базе данных: %v", err)
		case <-time.After(500 * time.Millisecond):
		}
	}

	query := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		height BIGINT NOT NULL,
		weight BIGINT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS nutritions (
		id BIGSERIAL PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		kkal BIGINT NOT NULL,
		protein BIGINT NOT NULL,
		carbohydrate BIGINT NOT NULL,
		fat BIGINT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS food_additives (
		id BIGSERIAL PRIMARY KEY,
		nutrition_id BIGINT NOT NULL REFERENCES nutritions(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		dose BIGINT NOT NULL,
		unit TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS nutritions_daily (
		id BIGSERIAL PRIMARY KEY,
		nutrition_id BIGINT NOT NULL REFERENCES nutritions(id) ON DELETE CASCADE,
		kkal BIGINT NOT NULL,
		protein BIGINT NOT NULL,
		carbohydrate BIGINT NOT NULL,
		fat BIGINT NOT NULL,
		date TIMESTAMPTZ NOT NULL
	);

	CREATE TABLE IF NOT EXISTS food_additives_daily (
		id BIGSERIAL PRIMARY KEY,
		nutrition_daily_id BIGINT NOT NULL REFERENCES nutritions_daily(id) ON DELETE CASCADE,
		food_additive_id BIGINT NOT NULL REFERENCES food_additives(id) ON DELETE CASCADE,
		taken BIGINT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS workout_plans (
		id BIGSERIAL PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		notes TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS workout_exercises (
		id BIGSERIAL PRIMARY KEY,
		workout_plan_id BIGINT NOT NULL REFERENCES workout_plans(id) ON DELETE CASCADE,
		split_day TEXT NOT NULL DEFAULT 'Общий день',
		name TEXT NOT NULL,
		target_sets BIGINT NOT NULL,
		target_reps BIGINT NOT NULL,
		target_weight BIGINT NOT NULL
	);

	ALTER TABLE workout_exercises ADD COLUMN IF NOT EXISTS split_day TEXT NOT NULL DEFAULT 'Общий день';

	CREATE TABLE IF NOT EXISTS workout_daily (
		id BIGSERIAL PRIMARY KEY,
		workout_plan_id BIGINT NOT NULL REFERENCES workout_plans(id) ON DELETE CASCADE,
		date TIMESTAMPTZ NOT NULL,
		notes TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS workout_sets (
		id BIGSERIAL PRIMARY KEY,
		workout_daily_id BIGINT NOT NULL REFERENCES workout_daily(id) ON DELETE CASCADE,
		workout_exercise_id BIGINT NOT NULL REFERENCES workout_exercises(id) ON DELETE CASCADE,
		set_number BIGINT NOT NULL,
		reps BIGINT NOT NULL,
		weight BIGINT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS telegram_sessions (
		chat_id BIGINT PRIMARY KEY,
		payload JSONB NOT NULL,
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE UNIQUE INDEX IF NOT EXISTS users_name_uidx ON users (name);
	CREATE UNIQUE INDEX IF NOT EXISTS nutritions_daily_nutrition_date_uidx ON nutritions_daily (nutrition_id, date);
	CREATE UNIQUE INDEX IF NOT EXISTS workout_daily_plan_date_uidx ON workout_daily (workout_plan_id, date);
	CREATE INDEX IF NOT EXISTS telegram_sessions_updated_at_idx ON telegram_sessions (updated_at);
	CREATE INDEX IF NOT EXISTS workout_sets_daily_id_idx ON workout_sets (workout_daily_id);
	CREATE INDEX IF NOT EXISTS workout_exercises_plan_id_idx ON workout_exercises (workout_plan_id);
	CREATE INDEX IF NOT EXISTS workout_exercises_plan_day_idx ON workout_exercises (workout_plan_id, split_day);
	CREATE INDEX IF NOT EXISTS food_additives_nutrition_id_idx ON food_additives (nutrition_id);
	CREATE INDEX IF NOT EXISTS food_additives_daily_nutrition_daily_id_idx ON food_additives_daily (nutrition_daily_id);`

	_, err = dbx.ExecContext(ctx, query)
	if err != nil {
		log.Fatalf("ошибка создания таблицы: %v", err)
	}

	if err := seedDefaultWorkoutPlan(ctx, dbx); err != nil {
		log.Fatalf("ошибка сидирования плана тренировки: %v", err)
	}

	return repository.NewDBX(dbx)
}

type seedWorkoutExercise struct {
	day    string
	name   string
	sets   int64
	reps   int64
	weight int64
}

func seedDefaultWorkoutPlan(ctx context.Context, db *sqlx.DB) error {
	const seedPlanName = "4-дневный сплит: грудь/спина/плечи/ноги"
	const seedPlanNotes = "Автозагрузка при старте docker-compose. Диапазоны и время упрощены до числовых целей; детали сохранены в названиях упражнений."

	seedExercises := []seedWorkoutExercise{
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Разминка: Кардио (5 мин)", sets: 1, reps: 5, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Разминка: Кошка–верблюд", sets: 1, reps: 10, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Разминка: Bird-dog (10/10)", sets: 1, reps: 10, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Жим гантелей лёжа", sets: 4, reps: 8, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Жим в Смите под углом 30°", sets: 3, reps: 10, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Сведения в кроссовере", sets: 3, reps: 12, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Подъём штанги на бицепс", sets: 3, reps: 8, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Молотки", sets: 3, reps: 10, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Планка (40 сек)", sets: 3, reps: 40, weight: 0},
		{day: "ДЕНЬ 1 — ГРУДЬ + БИЦЕПС + КОР", name: "Dead bug", sets: 3, reps: 10, weight: 0},

		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Разминка: Кардио (5 мин)", sets: 1, reps: 5, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Разминка: Ягодичный мост", sets: 1, reps: 15, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Разминка: Bird-dog (10/10)", sets: 1, reps: 10, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Тяга верхнего блока", sets: 4, reps: 10, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Тяга нижнего блока", sets: 4, reps: 10, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Тяга гантелей к поясу с упором", sets: 3, reps: 12, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Подтягивания (резинка)", sets: 3, reps: 8, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Отведения на заднюю дельту", sets: 4, reps: 12, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Pallof press", sets: 3, reps: 12, weight: 0},
		{day: "ДЕНЬ 2 — СПИНА + ЗАДНЯЯ ДЕЛЬТА + КОР", name: "Боковая планка (30 сек/сторона)", sets: 3, reps: 30, weight: 0},

		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Разминка: Кардио (5 мин)", sets: 1, reps: 5, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Разминка: Ротации плеч", sets: 1, reps: 10, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Разминка: Ягодичный мост", sets: 1, reps: 15, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Жим гантелей сидя с упором", sets: 4, reps: 8, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Махи в стороны", sets: 4, reps: 12, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Отведения в наклоне", sets: 4, reps: 12, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Махи на переднюю дельту", sets: 2, reps: 12, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Разгибания на трицепс (канат)", sets: 4, reps: 10, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Французский жим лёжа (лёгкий)", sets: 3, reps: 12, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Bird-dog (10/10)", sets: 3, reps: 10, weight: 0},
		{day: "ДЕНЬ 3 — ПЛЕЧИ + ТРИЦЕПС + КОР", name: "Планка (40 сек)", sets: 3, reps: 40, weight: 0},

		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Разминка: Кардио (5 мин)", sets: 1, reps: 5, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Разминка: Ягодичный мост", sets: 1, reps: 15, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Разминка: Выпады (10/10)", sets: 1, reps: 10, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Жим ногами", sets: 4, reps: 10, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Болгарские выпады (на ногу)", sets: 3, reps: 10, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Гакк-присед", sets: 3, reps: 10, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Сгибания ног", sets: 4, reps: 12, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Разгибания ног", sets: 3, reps: 12, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Ягодичный мост", sets: 3, reps: 15, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Dead bug", sets: 3, reps: 10, weight: 0},
		{day: "ДЕНЬ 4 — НОГИ + ЯГОДИЦЫ + КОР", name: "Pallof press", sets: 3, reps: 12, weight: 0},
	}

	seedUsers, err := resolveSeedUsersFromEnv()
	if err != nil {
		return err
	}

	for _, userName := range seedUsers {
		if err := seedWorkoutPlanForUser(ctx, db, userName, seedPlanName, seedPlanNotes, seedExercises); err != nil {
			return err
		}
		log.Printf("seed workout template ready: user=%s plan=%s exercises=%d", userName, seedPlanName, len(seedExercises))
	}

	return nil
}

func resolveSeedUsersFromEnv() ([]string, error) {
	raw := strings.TrimSpace(os.Getenv("SEED_TG_USER_IDS"))
	if raw == "" {
		return []string{"seed:workout-template"}, nil
	}

	parts := strings.Split(raw, ",")
	users := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))

	for _, part := range parts {
		idRaw := strings.TrimSpace(part)
		if idRaw == "" {
			continue
		}
		tgID, err := strconv.ParseInt(idRaw, 10, 64)
		if err != nil || tgID <= 0 {
			return nil, fmt.Errorf("SEED_TG_USER_IDS содержит некорректный id: %q", idRaw)
		}
		name := fmt.Sprintf("tg:%d", tgID)
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		users = append(users, name)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("SEED_TG_USER_IDS задан, но не содержит валидных id")
	}

	return users, nil
}

func seedWorkoutPlanForUser(
	ctx context.Context,
	db *sqlx.DB,
	userName string,
	planName string,
	planNotes string,
	exercises []seedWorkoutExercise,
) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var userID int64
	err = tx.GetContext(ctx, &userID,
		`INSERT INTO users (name, height, weight)
		 VALUES ($1, 0, 0)
		 ON CONFLICT (name)
		 DO UPDATE SET name = EXCLUDED.name
		 RETURNING id`,
		userName,
	)
	if err != nil {
		return fmt.Errorf("seed user upsert failed: %w", err)
	}

	var planID int64
	err = tx.GetContext(ctx, &planID,
		`SELECT id FROM workout_plans WHERE user_id=$1 AND name=$2 ORDER BY id LIMIT 1`,
		userID, planName,
	)
	if err != nil {
		if err != sql.ErrNoRows {
			return fmt.Errorf("seed plan lookup failed: %w", err)
		}
		err = tx.GetContext(ctx, &planID,
			`INSERT INTO workout_plans (user_id, name, notes)
			 VALUES ($1, $2, $3)
			 RETURNING id`,
			userID, planName, planNotes,
		)
		if err != nil {
			return fmt.Errorf("seed plan create failed: %w", err)
		}
	}

	var exerciseCount int64
	err = tx.GetContext(ctx, &exerciseCount, `SELECT COUNT(1) FROM workout_exercises WHERE workout_plan_id=$1`, planID)
	if err != nil {
		return fmt.Errorf("seed exercises count failed: %w", err)
	}

	if exerciseCount == 0 {
		for _, exercise := range exercises {
			_, err = tx.ExecContext(ctx,
				`INSERT INTO workout_exercises (workout_plan_id, split_day, name, target_sets, target_reps, target_weight)
				 VALUES ($1, $2, $3, $4, $5, $6)`,
				planID, exercise.day, exercise.name, exercise.sets, exercise.reps, exercise.weight,
			)
			if err != nil {
				return fmt.Errorf("seed exercise create failed: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("seed transaction commit failed: %w", err)
	}

	return nil
}
