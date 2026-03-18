package model

type WorkoutExercise struct {
	ID            int64  `json:"id" db:"id"`
	WorkoutPlanID int64  `json:"workout_plan_id" db:"workout_plan_id"`
	SplitDay      string `json:"split_day" db:"split_day"`
	Name          string `json:"name" db:"name"`
	TargetSets    int64  `json:"target_sets" db:"target_sets"`
	TargetReps    int64  `json:"target_reps" db:"target_reps"`
	TargetWeight  int64  `json:"target_weight" db:"target_weight"`
}
