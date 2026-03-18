package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"tgbot/internal/model"
	"tgbot/internal/repository"
)

type WorkoutService struct {
	repo *repository.DBX
}

func NewWorkoutService(repo *repository.DBX) *WorkoutService {
	return &WorkoutService{repo: repo}
}

func (s *WorkoutService) CreateWorkoutPlan(
	ctx context.Context,
	workoutPlan model.WorkoutPlan,
	exercises []model.WorkoutExercise,
) (model.WorkoutPlan, []model.WorkoutExercise, error) {
	if workoutPlan.UserID <= 0 {
		return model.WorkoutPlan{}, nil, fmt.Errorf("user_id is required")
	}
	if workoutPlan.Name == "" {
		return model.WorkoutPlan{}, nil, fmt.Errorf("workout plan name is required")
	}
	if len(exercises) == 0 {
		return model.WorkoutPlan{}, nil, fmt.Errorf("at least one exercise is required")
	}

	txRepo, err := s.repo.BeginTxx(ctx, nil)
	if err != nil {
		return model.WorkoutPlan{}, nil, err
	}
	defer func() {
		_ = txRepo.Rollback()
	}()

	id, err := txRepo.CreateWorkoutPlan(ctx, workoutPlan)
	if err != nil {
		return model.WorkoutPlan{}, nil, err
	}
	workoutPlan.ID = id

	created := make([]model.WorkoutExercise, 0, len(exercises))
	for _, exercise := range exercises {
		if exercise.Name == "" {
			return model.WorkoutPlan{}, nil, fmt.Errorf("exercise name is required")
		}
		if exercise.SplitDay == "" {
			exercise.SplitDay = "Общий день"
		}
		if exercise.TargetSets <= 0 || exercise.TargetReps <= 0 || exercise.TargetWeight < 0 {
			return model.WorkoutPlan{}, nil, fmt.Errorf("exercise targets are invalid")
		}

		exercise.WorkoutPlanID = id
		exerciseID, err := txRepo.CreateWorkoutExercise(ctx, exercise)
		if err != nil {
			return model.WorkoutPlan{}, nil, err
		}
		exercise.ID = exerciseID
		created = append(created, exercise)
	}

	if err := txRepo.Commit(); err != nil {
		return model.WorkoutPlan{}, nil, err
	}

	return workoutPlan, created, nil
}

func (s *WorkoutService) AddWorkoutIntake(
	ctx context.Context,
	workoutDaily model.WorkoutDaily,
	sets []model.WorkoutSet,
) (model.WorkoutDaily, []model.WorkoutSet, error) {
	if workoutDaily.WorkoutPlanID <= 0 {
		return model.WorkoutDaily{}, nil, fmt.Errorf("workout_plan_id is required")
	}
	if len(sets) == 0 {
		return model.WorkoutDaily{}, nil, fmt.Errorf("at least one set is required")
	}

	txRepo, err := s.repo.BeginTxx(ctx, nil)
	if err != nil {
		return model.WorkoutDaily{}, nil, err
	}
	defer func() {
		_ = txRepo.Rollback()
	}()

	date := normalizeWorkoutDate(workoutDaily.Date)

	stored, err := txRepo.ReadWorkoutDailyByPlanIDAndDate(ctx, workoutDaily.WorkoutPlanID, date)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return model.WorkoutDaily{}, nil, err
		}

		workoutDaily.Date = date
		id, err := txRepo.CreateWorkoutDaily(ctx, workoutDaily)
		if err != nil {
			return model.WorkoutDaily{}, nil, err
		}
		workoutDaily.ID = id
	} else {
		workoutDaily = stored
	}

	created := make([]model.WorkoutSet, 0, len(sets))
	for _, workoutSet := range sets {
		if workoutSet.WorkoutExerciseID <= 0 || workoutSet.SetNumber <= 0 || workoutSet.Reps <= 0 || workoutSet.Weight < 0 {
			return model.WorkoutDaily{}, nil, fmt.Errorf("invalid set values")
		}
		workoutSet.WorkoutDailyID = workoutDaily.ID
		id, err := txRepo.CreateWorkoutSet(ctx, workoutSet)
		if err != nil {
			return model.WorkoutDaily{}, nil, err
		}
		workoutSet.ID = id
		created = append(created, workoutSet)
	}

	if err := txRepo.Commit(); err != nil {
		return model.WorkoutDaily{}, nil, err
	}

	return workoutDaily, created, nil
}

func normalizeWorkoutDate(date time.Time) time.Time {
	if date.IsZero() {
		date = time.Now().UTC()
	}
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
