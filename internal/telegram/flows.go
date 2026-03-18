package telegram

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"tgbot/internal/model"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) handleFlowMessage(message *tgbotapi.Message) string {
	session, err := h.sessions.Get(h.ctx, message.Chat.ID)
	if err != nil {
		return fmt.Sprintf("ошибка: %v", err)
	}
	if session == nil {
		return "Я не понял сообщение. Нажми /help чтобы увидеть команды."
	}

	text := strings.TrimSpace(message.Text)
	if text == "" {
		return "Пустое сообщение. Введи значение или /cancel"
	}

	response := ""
	switch session.Flow {
	case flowPlan:
		response = h.handlePlanFlow(message, session, text)
	case flowIntake:
		response = h.handleIntakeFlow(message, session, text)
	case flowWPlan:
		response = h.handleWorkoutPlanFlow(message, session, text)
	case flowWIntake:
		response = h.handleWorkoutIntakeFlow(message, session, text)
	default:
		_ = h.sessions.Clear(h.ctx, message.Chat.ID)
		return "Сессия повреждена. Запусти команду заново."
	}

	_ = h.sessions.Save(h.ctx, message.Chat.ID)
	return response
}

func (h *Handler) handlePlanFlow(message *tgbotapi.Message, session *chatSession, text string) string {
	value, err := strconv.ParseInt(text, 10, 64)
	if session.Step <= 4 && (err != nil || value < 0) {
		return "Нужно целое неотрицательное число. Попробуй еще раз."
	}

	switch session.Step {
	case 1:
		session.Nutrition.Kkal = value
		session.Step = 2
		return "Шаг 2/5: введи белки"
	case 2:
		session.Nutrition.Protein = value
		session.Step = 3
		return "Шаг 3/5: введи углеводы"
	case 3:
		session.Nutrition.Carbohydrate = value
		session.Step = 4
		return "Шаг 4/5: введи жиры"
	case 4:
		session.Nutrition.Fat = value
		session.Step = 5
		return promptForStep(session)
	case 5:
		if strings.EqualFold(text, "/done") {
			user, userErr := h.getOrCreateUser(message)
			if userErr != nil {
				_ = h.sessions.Clear(h.ctx, message.Chat.ID)
				return fmt.Sprintf("ошибка: %v", userErr)
			}
			session.Nutrition.UserID = user.ID
			plan, adds, createErr := h.nutritionService.CreateNutritionPlan(h.ctx, session.Nutrition, session.PlanAdds)
			_ = h.sessions.Clear(h.ctx, message.Chat.ID)
			if createErr != nil {
				return fmt.Sprintf("ошибка: %v", createErr)
			}
			return formatPlanResponse(plan, adds)
		}
		return "Используй кнопку ➕ Добавка или ✅ Сохранить план"
	case 6:
		session.TempName = text
		session.Step = 7
		return promptForStep(session)
	case 7:
		dose, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || dose <= 0 {
			return "доза должна быть положительным числом"
		}
		session.TempDose = dose
		session.Step = 8
		return promptForStep(session)
	case 8:
		unit := text
		if strings.TrimSpace(unit) == "" {
			unit = "caps"
		}
		add, parseErr := parsePlanAdditiveLine(fmt.Sprintf("%s:%d:%s", session.TempName, session.TempDose, unit))
		if parseErr != nil {
			return parseErr.Error()
		}
		session.PlanAdds = append(session.PlanAdds, add)
		session.Step = 5
		return fmt.Sprintf("Добавка сохранена (%s). %s", add.Name, promptForStep(session))
	}

	return "Неожиданный шаг. /cancel и начни заново"
}

func (h *Handler) handleIntakeFlow(message *tgbotapi.Message, session *chatSession, text string) string {
	value, err := strconv.ParseInt(text, 10, 64)
	if session.Step <= 4 && (err != nil || value < 0) {
		return "Нужно целое неотрицательное число. Попробуй еще раз."
	}

	switch session.Step {
	case 1:
		session.Intake.Kkal = value
		session.Step = 2
		return "Шаг 2/5: введи белки"
	case 2:
		session.Intake.Protein = value
		session.Step = 3
		return "Шаг 3/5: введи углеводы"
	case 3:
		session.Intake.Carbohydrate = value
		session.Step = 4
		return "Шаг 4/5: введи жиры"
	case 4:
		session.Intake.Fat = value
		session.Intake.Date = time.Now()
		session.Step = 5
		return promptForStep(session)
	case 5:
		if strings.EqualFold(text, "/done") {
			user, userErr := h.getOrCreateUser(message)
			if userErr != nil {
				_ = h.sessions.Clear(h.ctx, message.Chat.ID)
				return fmt.Sprintf("ошибка: %v", userErr)
			}
			nutrition, readErr := h.db.ReadLatestNutritionByUserID(h.ctx, user.ID)
			if readErr != nil {
				_ = h.sessions.Clear(h.ctx, message.Chat.ID)
				if errors.Is(readErr, sql.ErrNoRows) {
					return "План питания не найден. Сначала /plan"
				}
				return fmt.Sprintf("ошибка: %v", readErr)
			}
			session.Intake.NutritionID = nutrition.ID
			daily, adds, addErr := h.nutritionService.AddDailyIntake(h.ctx, session.Intake, session.IntakeAdds)
			_ = h.sessions.Clear(h.ctx, message.Chat.ID)
			if addErr != nil {
				return fmt.Sprintf("ошибка: %v", addErr)
			}
			return formatIntakeResponse(daily, adds)
		}
		return "Используй кнопку ➕ Добавка или ✅ Сохранить прием"
	case 6:
		additiveID, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || additiveID <= 0 {
			return "id добавки должен быть положительным числом"
		}
		session.TempID = additiveID
		session.Step = 7
		return promptForStep(session)
	case 7:
		taken, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || taken <= 0 {
			return "taken должно быть положительным числом"
		}
		add, parseErr := parseIntakeAdditiveLine(fmt.Sprintf("%d:%d", session.TempID, taken))
		if parseErr != nil {
			return parseErr.Error()
		}
		session.IntakeAdds = append(session.IntakeAdds, add)
		session.Step = 5
		return fmt.Sprintf("Прием добавки сохранен (id=%d). %s", add.FoodAdditiveID, promptForStep(session))
	}

	return "Неожиданный шаг. /cancel и начни заново"
}

func (h *Handler) handleWorkoutPlanFlow(message *tgbotapi.Message, session *chatSession, text string) string {
	switch session.Step {
	case 1:
		if text == "" {
			return "Название не может быть пустым"
		}
		session.WorkoutPlan.Name = text
		session.Step = 2
		return "Шаг 2/3: введи заметки или '-'"
	case 2:
		if text != "-" {
			session.WorkoutPlan.Notes = text
		}
		session.Step = 3
		return promptForStep(session)
	case 3:
		if strings.EqualFold(text, "/done") {
			if len(session.Exercises) == 0 {
				return "Добавь хотя бы одно упражнение"
			}
			user, userErr := h.getOrCreateUser(message)
			if userErr != nil {
				_ = h.sessions.Clear(h.ctx, message.Chat.ID)
				return fmt.Sprintf("ошибка: %v", userErr)
			}
			session.WorkoutPlan.UserID = user.ID
			plan, exercises, createErr := h.workoutService.CreateWorkoutPlan(h.ctx, session.WorkoutPlan, session.Exercises)
			_ = h.sessions.Clear(h.ctx, message.Chat.ID)
			if createErr != nil {
				return fmt.Sprintf("ошибка: %v", createErr)
			}
			return formatWorkoutPlanResponse(plan, exercises)
		}
		return "Используй кнопку ➕ Упражнение или ✅ Сохранить план"
	case 4:
		if strings.TrimSpace(text) == "" {
			return "День сплита не может быть пустым"
		}
		session.TempDay = strings.TrimSpace(text)
		session.Step = 5
		return promptForStep(session)
	case 5:
		if text == "" {
			return "Название упражнения не может быть пустым"
		}
		session.TempName = text
		session.Step = 6
		return promptForStep(session)
	case 6:
		sets, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || sets <= 0 {
			return "количество подходов должно быть положительным числом"
		}
		session.TempID = sets
		session.Step = 7
		return promptForStep(session)
	case 7:
		reps, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || reps <= 0 {
			return "количество повторений должно быть положительным числом"
		}
		session.TempReps = reps
		session.Step = 8
		return promptForStep(session)
	case 8:
		weight, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || weight < 0 {
			return "вес должен быть неотрицательным числом"
		}
		exercise := model.WorkoutExercise{
			SplitDay:     session.TempDay,
			Name:         session.TempName,
			TargetSets:   session.TempID,
			TargetReps:   session.TempReps,
			TargetWeight: weight,
		}
		session.Exercises = append(session.Exercises, exercise)
		session.Step = 3
		return fmt.Sprintf("Упражнение сохранено (%s, %s). %s", exercise.Name, exercise.SplitDay, promptForStep(session))
	}

	return "Неожиданный шаг. /cancel и начни заново"
}

func (h *Handler) handleWorkoutIntakeFlow(message *tgbotapi.Message, session *chatSession, text string) string {
	switch session.Step {
	case 0:
		return "Сначала выбери день тренировки кнопкой ниже"
	case 1:
		if strings.EqualFold(text, "/done") {
			if len(session.WorkoutSets) == 0 {
				return "Добавь хотя бы один подход"
			}
			daily, sets, addErr := h.workoutService.AddWorkoutIntake(h.ctx, session.WorkoutDay, session.WorkoutSets)
			_ = h.sessions.Clear(h.ctx, message.Chat.ID)
			if addErr != nil {
				return fmt.Sprintf("ошибка: %v", addErr)
			}
			response := formatWorkoutIntakeResponse(daily, sets, session.Exercises)
			response += h.buildProgressionSummary(session, sets)
			return response
		}
		return "Выбери упражнение кнопкой ниже"
	case 2:
		reps, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || reps <= 0 {
			return "повторения должны быть положительным числом"
		}
		session.TempReps = reps
		session.Step = 3
		return promptForStep(session)
	case 3:
		weight, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || weight < 0 {
			return "вес должен быть неотрицательным числом"
		}
		if session.SelectedExerciseID <= 0 {
			return "Сначала выбери упражнение"
		}
		if weight > 250 {
			session.TempWeight = weight
			session.Step = 4
			return fmt.Sprintf("Внимание: вес %d выглядит очень большим. Подтвердить?", weight)
		}
		return h.appendWorkoutSetFromSession(session, weight)
	case 4:
		weight, parseErr := strconv.ParseInt(text, 10, 64)
		if parseErr != nil || weight < 0 {
			return "Введи корректный вес или используй кнопки подтверждения"
		}
		return h.appendWorkoutSetFromSession(session, weight)
	}

	return "Неожиданный шаг. /cancel и начни заново"
}

func (h *Handler) buildProgressionSummary(session *chatSession, sets []model.WorkoutSet) string {
	if len(session.PrevSetByExercise) == 0 {
		return ""
	}
	bestCurrent := map[int64]model.WorkoutSet{}
	for _, workoutSet := range sets {
		prev, ok := bestCurrent[workoutSet.WorkoutExerciseID]
		if !ok || workoutSet.Weight > prev.Weight || (workoutSet.Weight == prev.Weight && workoutSet.Reps > prev.Reps) {
			bestCurrent[workoutSet.WorkoutExerciseID] = workoutSet
		}
	}
	lines := []string{"\nПрогрессия относительно прошлой тренировки:"}
	added := false
	for _, exercise := range session.Exercises {
		current, okCurrent := bestCurrent[exercise.ID]
		prev, okPrev := session.PrevSetByExercise[exercise.ID]
		if !okCurrent || !okPrev {
			continue
		}
		deltaWeight := current.Weight - prev.Weight
		deltaReps := current.Reps - prev.Reps
		lines = append(lines, fmt.Sprintf("- %s: вес %+d, повторения %+d", exercise.Name, deltaWeight, deltaReps))
		added = true
	}
	if !added {
		return ""
	}
	return "\n" + strings.Join(lines, "\n")
}
