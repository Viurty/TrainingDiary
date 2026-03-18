package telegram

import (
	"fmt"
	"strconv"
	"strings"
	"tgbot/internal/model"
)

func parsePlanAdditiveLine(text string) (model.FoodAdditive, error) {
	parts := strings.Split(strings.TrimSpace(text), ":")
	if len(parts) != 3 {
		return model.FoodAdditive{}, fmt.Errorf("формат добавки: название:доза:единица (пример: креатин:5:г)")
	}
	dose, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || dose <= 0 {
		return model.FoodAdditive{}, fmt.Errorf("доза должна быть положительным числом")
	}
	return model.FoodAdditive{Name: parts[0], Dose: dose, Unit: parts[2]}, nil
}

func parseIntakeAdditiveLine(text string) (model.FoodAdditiveDaily, error) {
	parts := strings.Split(strings.TrimSpace(text), ":")
	if len(parts) != 2 {
		return model.FoodAdditiveDaily{}, fmt.Errorf("формат: idДобавки:принято (пример: 1:5)")
	}
	additiveID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || additiveID <= 0 {
		return model.FoodAdditiveDaily{}, fmt.Errorf("id добавки должен быть положительным числом")
	}
	taken, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || taken <= 0 {
		return model.FoodAdditiveDaily{}, fmt.Errorf("принятое количество должно быть положительным числом")
	}
	return model.FoodAdditiveDaily{FoodAdditiveID: additiveID, Taken: taken}, nil
}

func parseWorkoutExerciseLine(text string) (model.WorkoutExercise, error) {
	parts := strings.Split(strings.TrimSpace(text), ":")
	if len(parts) != 4 {
		return model.WorkoutExercise{}, fmt.Errorf("формат упражнения: название:подходы:повторения:вес (пример: жим:4:8:80)")
	}
	targetSets, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || targetSets <= 0 {
		return model.WorkoutExercise{}, fmt.Errorf("подходы должны быть положительным числом")
	}
	targetReps, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || targetReps <= 0 {
		return model.WorkoutExercise{}, fmt.Errorf("повторения должны быть положительным числом")
	}
	targetWeight, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || targetWeight < 0 {
		return model.WorkoutExercise{}, fmt.Errorf("вес должен быть неотрицательным числом")
	}
	return model.WorkoutExercise{Name: parts[0], TargetSets: targetSets, TargetReps: targetReps, TargetWeight: targetWeight}, nil
}

func parseWorkoutSetLine(text string) (model.WorkoutSet, error) {
	parts := strings.Split(strings.TrimSpace(text), ":")
	if len(parts) != 4 {
		return model.WorkoutSet{}, fmt.Errorf("формат подхода: idУпражнения:подход:повторения:вес (пример: 1:1:8:80)")
	}
	workoutExerciseID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || workoutExerciseID <= 0 {
		return model.WorkoutSet{}, fmt.Errorf("id упражнения должен быть положительным числом")
	}
	setNumber, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || setNumber <= 0 {
		return model.WorkoutSet{}, fmt.Errorf("номер подхода должен быть положительным числом")
	}
	reps, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || reps <= 0 {
		return model.WorkoutSet{}, fmt.Errorf("повторения должны быть положительным числом")
	}
	weight, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || weight < 0 {
		return model.WorkoutSet{}, fmt.Errorf("вес должен быть неотрицательным числом")
	}
	return model.WorkoutSet{WorkoutExerciseID: workoutExerciseID, SetNumber: setNumber, Reps: reps, Weight: weight}, nil
}
