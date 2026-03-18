package model

import "time"

type WorkoutDaily struct {
	ID            int64     `json:"id" db:"id"`
	WorkoutPlanID int64     `json:"workout_plan_id" db:"workout_plan_id"`
	Date          time.Time `json:"date" db:"date"`
	Notes         string    `json:"notes" db:"notes"`
}
