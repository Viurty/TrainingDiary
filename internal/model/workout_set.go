package model

type WorkoutSet struct {
	ID                int64 `json:"id" db:"id"`
	WorkoutDailyID    int64 `json:"workout_daily_id" db:"workout_daily_id"`
	WorkoutExerciseID int64 `json:"workout_exercise_id" db:"workout_exercise_id"`
	SetNumber         int64 `json:"set_number" db:"set_number"`
	Reps              int64 `json:"reps" db:"reps"`
	Weight            int64 `json:"weight" db:"weight"`
}
