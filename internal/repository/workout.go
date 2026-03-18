package repository

import (
	"context"
	"time"

	"tgbot/internal/model"

	"github.com/jmoiron/sqlx"
)

type WorkoutSetHistoryItem struct {
	Date      time.Time `db:"date"`
	SetNumber int64     `db:"set_number"`
	Reps      int64     `db:"reps"`
	Weight    int64     `db:"weight"`
}

func (d *DBX) CreateWorkoutPlan(ctx context.Context, workoutPlan model.WorkoutPlan) (int64, error) {
	var id int64
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&id,
		"INSERT INTO workout_plans (user_id, name, notes) VALUES ($1, $2, $3) RETURNING id",
		workoutPlan.UserID,
		workoutPlan.Name,
		workoutPlan.Notes,
	)
	return id, err
}

func (d *DBX) ReadLatestWorkoutPlanByUserID(ctx context.Context, userID int64) (model.WorkoutPlan, error) {
	var workoutPlan model.WorkoutPlan
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&workoutPlan,
		"SELECT * FROM workout_plans WHERE user_id=$1 ORDER BY id DESC LIMIT 1",
		userID,
	)
	return workoutPlan, err
}

func (d *DBX) CreateWorkoutExercise(ctx context.Context, exercise model.WorkoutExercise) (int64, error) {
	var id int64
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&id,
		"INSERT INTO workout_exercises (workout_plan_id, split_day, name, target_sets, target_reps, target_weight) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		exercise.WorkoutPlanID,
		exercise.SplitDay,
		exercise.Name,
		exercise.TargetSets,
		exercise.TargetReps,
		exercise.TargetWeight,
	)
	return id, err
}

func (d *DBX) ReadWorkoutExercisesByPlanID(ctx context.Context, workoutPlanID int64) ([]model.WorkoutExercise, error) {
	var exercises []model.WorkoutExercise
	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&exercises,
		"SELECT * FROM workout_exercises WHERE workout_plan_id = $1 ORDER BY split_day, id ASC",
		workoutPlanID,
	)
	return exercises, err
}

func (d *DBX) ReadWorkoutExercisesByPlanIDAndDay(ctx context.Context, workoutPlanID int64, splitDay string) ([]model.WorkoutExercise, error) {
	var exercises []model.WorkoutExercise
	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&exercises,
		"SELECT * FROM workout_exercises WHERE workout_plan_id = $1 AND split_day = $2 ORDER BY id ASC",
		workoutPlanID,
		splitDay,
	)
	return exercises, err
}

func (d *DBX) ReadWorkoutDaysByPlanID(ctx context.Context, workoutPlanID int64) ([]string, error) {
	var days []string
	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&days,
		"SELECT DISTINCT split_day FROM workout_exercises WHERE workout_plan_id = $1 ORDER BY split_day ASC",
		workoutPlanID,
	)
	return days, err
}

func (d *DBX) ReadWorkoutDailyByPlanIDAndDate(ctx context.Context, workoutPlanID int64, date time.Time) (model.WorkoutDaily, error) {
	var workoutDaily model.WorkoutDaily
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&workoutDaily,
		"SELECT * FROM workout_daily WHERE workout_plan_id=$1 AND date=$2",
		workoutPlanID,
		date,
	)
	return workoutDaily, err
}

func (d *DBX) CreateWorkoutDaily(ctx context.Context, workoutDaily model.WorkoutDaily) (int64, error) {
	var id int64
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&id,
		"INSERT INTO workout_daily (workout_plan_id, date, notes) VALUES ($1, $2, $3) RETURNING id",
		workoutDaily.WorkoutPlanID,
		workoutDaily.Date,
		workoutDaily.Notes,
	)
	return id, err
}

func (d *DBX) CreateWorkoutSet(ctx context.Context, workoutSet model.WorkoutSet) (int64, error) {
	var id int64
	err := sqlx.GetContext(
		ctx,
		d.queryer(),
		&id,
		"INSERT INTO workout_sets (workout_daily_id, workout_exercise_id, set_number, reps, weight) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		workoutSet.WorkoutDailyID,
		workoutSet.WorkoutExerciseID,
		workoutSet.SetNumber,
		workoutSet.Reps,
		workoutSet.Weight,
	)
	return id, err
}

func (d *DBX) ReadWorkoutSetsByDailyID(ctx context.Context, workoutDailyID int64) ([]model.WorkoutSet, error) {
	var sets []model.WorkoutSet
	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&sets,
		"SELECT * FROM workout_sets WHERE workout_daily_id = $1 ORDER BY workout_exercise_id, set_number",
		workoutDailyID,
	)
	return sets, err
}

func (d *DBX) ReadPreviousWorkoutSetsByPlanAndDay(
	ctx context.Context,
	workoutPlanID int64,
	day string,
	beforeDate time.Time,
) ([]model.WorkoutSet, error) {
	var sets []model.WorkoutSet
	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&sets,
		`WITH latest_day AS (
			SELECT wd.id
			FROM workout_daily wd
			JOIN workout_sets ws ON ws.workout_daily_id = wd.id
			JOIN workout_exercises we ON we.id = ws.workout_exercise_id
			WHERE wd.workout_plan_id = $1 AND wd.date < $2 AND we.split_day = $3
			ORDER BY wd.date DESC
			LIMIT 1
		)
		SELECT ws.*
		FROM workout_sets ws
		JOIN workout_exercises we ON we.id = ws.workout_exercise_id
		WHERE ws.workout_daily_id IN (SELECT id FROM latest_day) AND we.split_day = $3
		ORDER BY ws.workout_exercise_id, ws.set_number DESC`,
		workoutPlanID,
		beforeDate,
		day,
	)
	return sets, err
}

func (d *DBX) ReadRecentWorkoutHistoryByExerciseID(
	ctx context.Context,
	exerciseID int64,
	limit int,
) ([]WorkoutSetHistoryItem, error) {
	if limit <= 0 {
		limit = 5
	}
	var items []WorkoutSetHistoryItem
	err := sqlx.SelectContext(
		ctx,
		d.queryer(),
		&items,
		`SELECT wd.date, ws.set_number, ws.reps, ws.weight
		 FROM workout_sets ws
		 JOIN workout_daily wd ON wd.id = ws.workout_daily_id
		 WHERE ws.workout_exercise_id = $1
		 ORDER BY wd.date DESC, ws.set_number DESC
		 LIMIT $2`,
		exerciseID,
		limit,
	)
	return items, err
}
