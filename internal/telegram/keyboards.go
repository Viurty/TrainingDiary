package telegram

import (
	"fmt"
	"strconv"
	"tgbot/internal/model"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func mainMenuKeyboard() tgbotapi.ReplyKeyboardMarkup {
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🏋️ Начать тренировку"),
			tgbotapi.NewKeyboardButton("🧩 План тренировки"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🍽 План питания"),
			tgbotapi.NewKeyboardButton("✅ Прием пищи/добавок"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("ℹ️ Помощь"),
		),
	)
	keyboard.ResizeKeyboard = true
	keyboard.OneTimeKeyboard = false
	keyboard.Selective = false
	return keyboard
}

func (h *Handler) BuildFlowKeyboard(chatID int64) *tgbotapi.InlineKeyboardMarkup {
	session, err := h.sessions.Get(h.ctx, chatID)
	if err != nil || session == nil {
		return nil
	}

	rows := [][]tgbotapi.InlineKeyboardButton{}
	if session.Step > 1 {
		row := []tgbotapi.InlineKeyboardButton{tgbotapi.NewInlineKeyboardButtonData("⬅️ Назад", "back")}
		if (session.Flow == flowWPlan && session.Step == 2) || (session.Flow == flowPlan && session.Step == 8) {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData("⏭ Пропустить", "skip"))
		}
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(row...))
	}

	switch session.Flow {
	case flowPlan:
		if session.Step == 5 {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("➕ Добавка", "plan_add"),
				tgbotapi.NewInlineKeyboardButtonData("✅ Сохранить план", "done"),
			))
		}
	case flowIntake:
		if session.Step == 5 {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("➕ Добавка", "intake_add"),
				tgbotapi.NewInlineKeyboardButtonData("✅ Сохранить прием", "done"),
			))
		}
		if session.Step == 6 && len(session.AvailableAdditives) > 0 {
			for _, additive := range session.AvailableAdditives {
				label := fmt.Sprintf("%s (%d%s)", additive.Name, additive.Dose, additive.Unit)
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(label, fmt.Sprintf("intake_pick_add:%d", additive.ID)),
				))
			}
		}
	case flowWPlan:
		if session.Step == 3 {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("➕ Упражнение", "wplan_add"),
				tgbotapi.NewInlineKeyboardButtonData("✅ Сохранить план", "wplan_finish"),
			))
		}
	case flowWIntake:
		if session.Step == 0 {
			for i, day := range session.AvailableWorkoutDays {
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(day, fmt.Sprintf("wintake_day_idx:%d", i)),
				))
			}
		}
		if session.Step == 1 {
			for _, exercise := range session.Exercises {
				completed := completedSetsForExercise(session.WorkoutSets, exercise.ID)
				label := fmt.Sprintf("%s (%d/%d)", exercise.Name, completed, exercise.TargetSets)
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(label, fmt.Sprintf("wintake_select:%d", exercise.ID)),
				))
			}
			if len(session.PreviousDaySets) > 0 && len(session.WorkoutSets) == 0 {
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("♻️ Повторить прошлую тренировку дня", "wintake_repeat_day"),
				))
			}
			if session.SelectedExerciseID != 0 {
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("🔁 Повторить прошлый подход", "wintake_repeat"),
				))
			}
			if len(session.WorkoutSets) > 0 {
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("↩️ Удалить последний подход", "wintake_delete_last"),
				))
			}
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("✅ Завершить тренировку", "wintake_finish"),
			))
		}
		if session.Step == 2 {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("6", "wintake_reps:6"),
				tgbotapi.NewInlineKeyboardButtonData("8", "wintake_reps:8"),
				tgbotapi.NewInlineKeyboardButtonData("10", "wintake_reps:10"),
				tgbotapi.NewInlineKeyboardButtonData("12", "wintake_reps:12"),
			))
			if session.SelectedExerciseID != 0 {
				if _, ok := session.LastSetByExercise[session.SelectedExerciseID]; ok {
					rows = append(rows, tgbotapi.NewInlineKeyboardRow(
						tgbotapi.NewInlineKeyboardButtonData("🔁 Повторить прошлый подход", "wintake_repeat"),
					))
				}
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("🔄 Сменить упражнение", "wintake_switch_exercise"),
				))
			}
		}
		if session.Step == 3 {
			weights := []int64{20, 40, 60, 80}
			if session.SelectedExerciseID != 0 {
				if last, ok := session.LastSetByExercise[session.SelectedExerciseID]; ok {
					weights = []int64{last.Weight - 5, last.Weight, last.Weight + 5, last.Weight + 10}
				} else {
					for _, exercise := range session.Exercises {
						if exercise.ID == session.SelectedExerciseID {
							weights = []int64{maxInt64(exercise.TargetWeight-10, 0), exercise.TargetWeight, exercise.TargetWeight + 5, exercise.TargetWeight + 10}
							break
						}
					}
				}
			}
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(strconv.FormatInt(maxInt64(weights[0], 0), 10), fmt.Sprintf("wintake_weight:%d", maxInt64(weights[0], 0))),
				tgbotapi.NewInlineKeyboardButtonData(strconv.FormatInt(maxInt64(weights[1], 0), 10), fmt.Sprintf("wintake_weight:%d", maxInt64(weights[1], 0))),
				tgbotapi.NewInlineKeyboardButtonData(strconv.FormatInt(maxInt64(weights[2], 0), 10), fmt.Sprintf("wintake_weight:%d", maxInt64(weights[2], 0))),
				tgbotapi.NewInlineKeyboardButtonData(strconv.FormatInt(maxInt64(weights[3], 0), 10), fmt.Sprintf("wintake_weight:%d", maxInt64(weights[3], 0))),
			))
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("🔄 Сменить упражнение", "wintake_switch_exercise"),
			))
		}
		if session.Step == 4 {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("✅ Подтвердить вес", "wintake_confirm_weight"),
				tgbotapi.NewInlineKeyboardButtonData("✏️ Исправить вес", "wintake_edit_weight"),
			))
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("🔄 Сменить упражнение", "wintake_switch_exercise"),
			))
		}
	}

	if len(rows) == 0 {
		return nil
	}

	keyboard := tgbotapi.NewInlineKeyboardMarkup(rows...)
	return &keyboard
}

func completedSetsForExercise(sets []model.WorkoutSet, exerciseID int64) int64 {
	var count int64
	for _, workoutSet := range sets {
		if workoutSet.WorkoutExerciseID == exerciseID {
			count++
		}
	}
	return count
}

func maxInt64(value int64, min int64) int64 {
	if value < min {
		return min
	}
	return value
}
