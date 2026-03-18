package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"tgbot/internal/model"
	"tgbot/internal/repository"
	"time"
)

type NutritionService struct {
	repo *repository.DBX
}

func NewNutritionService(repo *repository.DBX) *NutritionService {
	return &NutritionService{repo: repo}
}

func (s *NutritionService) CreateNutritionPlan(
	ctx context.Context,
	nutrition model.Nutrition,
	additives []model.FoodAdditive,
) (model.Nutrition, []model.FoodAdditive, error) {
	if nutrition.UserID <= 0 {
		return model.Nutrition{}, nil, fmt.Errorf("user_id is required")
	}
	if nutrition.Kkal < 0 || nutrition.Protein < 0 || nutrition.Carbohydrate < 0 || nutrition.Fat < 0 {
		return model.Nutrition{}, nil, fmt.Errorf("macros must be non-negative")
	}

	txRepo, err := s.repo.BeginTxx(ctx, nil)
	if err != nil {
		return model.Nutrition{}, nil, err
	}
	defer func() {
		_ = txRepo.Rollback()
	}()

	id, err := txRepo.CreateNutrition(ctx, nutrition)
	if err != nil {
		return model.Nutrition{}, nil, err
	}
	nutrition.ID = id

	created := make([]model.FoodAdditive, 0, len(additives))
	for _, additive := range additives {
		if additive.Name == "" || additive.Unit == "" {
			return model.Nutrition{}, nil, fmt.Errorf("additive name and unit are required")
		}
		if additive.Dose <= 0 {
			return model.Nutrition{}, nil, fmt.Errorf("additive dose must be positive")
		}

		additive.NutritionID = id
		additiveID, err := txRepo.CreateFoodAdditives(ctx, additive)
		if err != nil {
			return model.Nutrition{}, nil, err
		}
		additive.ID = additiveID
		created = append(created, additive)
	}

	if err := txRepo.Commit(); err != nil {
		return model.Nutrition{}, nil, err
	}

	return nutrition, created, nil
}

func (s *NutritionService) AddDailyIntake(
	ctx context.Context,
	daily model.NutritionDaily,
	additives []model.FoodAdditiveDaily,
) (model.NutritionDaily, []model.FoodAdditiveDaily, error) {
	if daily.NutritionID <= 0 {
		return model.NutritionDaily{}, nil, fmt.Errorf("nutrition_id is required")
	}
	if daily.Kkal < 0 || daily.Protein < 0 || daily.Carbohydrate < 0 || daily.Fat < 0 {
		return model.NutritionDaily{}, nil, fmt.Errorf("macros must be non-negative")
	}

	txRepo, err := s.repo.BeginTxx(ctx, nil)
	if err != nil {
		return model.NutritionDaily{}, nil, err
	}
	defer func() {
		_ = txRepo.Rollback()
	}()

	date := normalizeDate(daily.Date)

	stored, err := txRepo.ReadNutritionDailyByNutritionIDAndDate(ctx, daily.NutritionID, date)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return model.NutritionDaily{}, nil, err
		}

		daily.Date = date
		id, err := txRepo.CreateNutritionDaily(ctx, daily)
		if err != nil {
			return model.NutritionDaily{}, nil, err
		}
		daily.ID = id
	} else {
		delta := daily
		daily = stored
		if delta.Kkal != 0 || delta.Protein != 0 || delta.Carbohydrate != 0 || delta.Fat != 0 {
			err := txRepo.AddNutritionDailyIntake(ctx, daily.ID, delta.Kkal, delta.Protein, delta.Carbohydrate, delta.Fat)
			if err != nil {
				return model.NutritionDaily{}, nil, err
			}
			stored.Kkal += delta.Kkal
			stored.Protein += delta.Protein
			stored.Carbohydrate += delta.Carbohydrate
			stored.Fat += delta.Fat
		}
		daily = stored
	}

	created := make([]model.FoodAdditiveDaily, 0, len(additives))
	for _, additive := range additives {
		if additive.FoodAdditiveID <= 0 {
			return model.NutritionDaily{}, nil, fmt.Errorf("food_additive_id is required")
		}
		if additive.Taken <= 0 {
			return model.NutritionDaily{}, nil, fmt.Errorf("taken must be positive")
		}

		item, err := txRepo.ReadFoodAdditiveDailyByNutritionDailyIDAndFoodAdditiveID(
			ctx,
			daily.ID,
			additive.FoodAdditiveID,
		)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return model.NutritionDaily{}, nil, err
			}

			additive.NutritionDailyID = daily.ID
			id, err := txRepo.CreateFoodAdditiveDaily(ctx, additive)
			if err != nil {
				return model.NutritionDaily{}, nil, err
			}
			additive.ID = id
			created = append(created, additive)
			continue
		}

		err = txRepo.AddFoodAdditiveDailyTaken(ctx, item.ID, additive.Taken)
		if err != nil {
			return model.NutritionDaily{}, nil, err
		}
		item.Taken += additive.Taken
		created = append(created, item)
	}

	if err := txRepo.Commit(); err != nil {
		return model.NutritionDaily{}, nil, err
	}

	return daily, created, nil
}

func normalizeDate(date time.Time) time.Time {
	if date.IsZero() {
		date = time.Now().UTC()
	}
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
