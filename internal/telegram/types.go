package telegram

import "tgbot/internal/model"

type flowType string

const (
	flowPlan    flowType = "plan"
	flowIntake  flowType = "intake"
	flowWPlan   flowType = "wplan"
	flowWIntake flowType = "wintake"
)

type chatSession struct {
	Flow flowType `json:"flow"`
	Step int      `json:"step"`

	Nutrition            model.Nutrition            `json:"nutrition"`
	PlanAdds             []model.FoodAdditive       `json:"plan_adds"`
	AvailableAdditives   []model.FoodAdditive       `json:"available_additives"`
	Intake               model.NutritionDaily       `json:"intake"`
	IntakeAdds           []model.FoodAdditiveDaily  `json:"intake_adds"`
	WorkoutPlan          model.WorkoutPlan          `json:"workout_plan"`
	AllExercises         []model.WorkoutExercise    `json:"all_exercises"`
	Exercises            []model.WorkoutExercise    `json:"exercises"`
	AvailableWorkoutDays []string                   `json:"available_workout_days"`
	SelectedDay          string                     `json:"selected_day"`
	WorkoutDay           model.WorkoutDaily         `json:"workout_day"`
	WorkoutSets          []model.WorkoutSet         `json:"workout_sets"`
	PreviousDaySets      []model.WorkoutSet         `json:"previous_day_sets"`
	PrevSetByExercise    map[int64]model.WorkoutSet `json:"prev_set_by_exercise"`

	TempName   string `json:"temp_name"`
	TempDay    string `json:"temp_day"`
	TempDose   int64  `json:"temp_dose"`
	TempUnit   string `json:"temp_unit"`
	TempID     int64  `json:"temp_id"`
	TempReps   int64  `json:"temp_reps"`
	TempWeight int64  `json:"temp_weight"`

	SelectedExerciseID int64                      `json:"selected_exercise_id"`
	NextSetNumber      map[int64]int64            `json:"next_set_number"`
	LastSetByExercise  map[int64]model.WorkoutSet `json:"last_set_by_exercise"`
}
