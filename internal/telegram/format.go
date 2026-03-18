package telegram

import (
	"fmt"
	"strings"
	"tgbot/internal/model"
)

func formatPlanResponse(plan model.Nutrition, additives []model.FoodAdditive) string {
	builder := strings.Builder{}
	builder.WriteString("План создан.\n")
	builder.WriteString(fmt.Sprintf("КБЖУ: %d/%d/%d/%d\n", plan.Kkal, plan.Protein, plan.Carbohydrate, plan.Fat))
	if len(additives) > 0 {
		builder.WriteString("Добавки:\n")
		for _, additive := range additives {
			builder.WriteString(fmt.Sprintf("- %d: %s %d%s\n", additive.ID, additive.Name, additive.Dose, additive.Unit))
		}
	}
	return builder.String()
}

func formatIntakeResponse(daily model.NutritionDaily, additives []model.FoodAdditiveDaily) string {
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("Прием добавлен (дата: %s).\n", daily.Date.Format("2006-01-02")))
	builder.WriteString(fmt.Sprintf("КБЖУ: %d/%d/%d/%d\n", daily.Kkal, daily.Protein, daily.Carbohydrate, daily.Fat))
	if len(additives) > 0 {
		builder.WriteString("Добавки:\n")
		for _, additive := range additives {
			builder.WriteString(fmt.Sprintf("- %d: +%d\n", additive.FoodAdditiveID, additive.Taken))
		}
	}
	return builder.String()
}

func formatWorkoutPlanResponse(workoutPlan model.WorkoutPlan, exercises []model.WorkoutExercise) string {
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("План тренировки создан (id=%d).\n", workoutPlan.ID))
	builder.WriteString(fmt.Sprintf("Название: %s\n", workoutPlan.Name))
	builder.WriteString("Упражнения по дням:\n")
	lastDay := ""
	for _, exercise := range exercises {
		day := exercise.SplitDay
		if strings.TrimSpace(day) == "" {
			day = "Общий день"
		}
		if day != lastDay {
			builder.WriteString(fmt.Sprintf("📅 %s\n", day))
			lastDay = day
		}
		builder.WriteString(fmt.Sprintf("- %d: %s — %d подходов × %d повторений, целевой вес %d\n", exercise.ID, exercise.Name, exercise.TargetSets, exercise.TargetReps, exercise.TargetWeight))
	}
	return builder.String()
}

func formatWorkoutIntakeResponse(workoutDaily model.WorkoutDaily, sets []model.WorkoutSet, exercises []model.WorkoutExercise) string {
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("Тренировка записана (дата: %s).\n", workoutDaily.Date.Format("2006-01-02")))

	nameByID := make(map[int64]string, len(exercises))
	for _, exercise := range exercises {
		nameByID[exercise.ID] = exercise.Name
	}

	grouped := make(map[int64][]model.WorkoutSet)
	order := make([]int64, 0, len(sets))
	seen := make(map[int64]bool)
	for _, workoutSet := range sets {
		if !seen[workoutSet.WorkoutExerciseID] {
			seen[workoutSet.WorkoutExerciseID] = true
			order = append(order, workoutSet.WorkoutExerciseID)
		}
		grouped[workoutSet.WorkoutExerciseID] = append(grouped[workoutSet.WorkoutExerciseID], workoutSet)
	}

	builder.WriteString("Подходы по упражнениям:\n")
	var totalSets int64
	var totalVolume int64
	bestWeight := int64(0)
	bestExercise := ""
	for _, exerciseID := range order {
		exerciseName := nameByID[exerciseID]
		if exerciseName == "" {
			exerciseName = fmt.Sprintf("Упражнение #%d", exerciseID)
		}
		builder.WriteString(fmt.Sprintf("🏋️ %s\n", exerciseName))
		for _, workoutSet := range grouped[exerciseID] {
			totalSets++
			totalVolume += workoutSet.Reps * workoutSet.Weight
			if workoutSet.Weight > bestWeight {
				bestWeight = workoutSet.Weight
				bestExercise = exerciseName
			}
			builder.WriteString(fmt.Sprintf("- Подход %d: %d повторений, вес %d\n", workoutSet.SetNumber, workoutSet.Reps, workoutSet.Weight))
		}
	}
	builder.WriteString("\nИтоги дня:\n")
	builder.WriteString(fmt.Sprintf("- Выполнено подходов: %d\n", totalSets))
	builder.WriteString(fmt.Sprintf("- Тоннаж: %d кг\n", totalVolume))
	if bestWeight > 0 {
		builder.WriteString(fmt.Sprintf("- Лучший подход по весу: %s — %d кг\n", bestExercise, bestWeight))
	}

	return builder.String()
}
