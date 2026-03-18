package telegram

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"tgbot/internal/model"
	"tgbot/internal/repository"
	"tgbot/internal/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	ctx              context.Context
	db               *repository.DBX
	nutritionService *service.NutritionService
	workoutService   *service.WorkoutService
	sessions         *SessionManager
}

func NewHandler(ctx context.Context, db *repository.DBX, nutritionService *service.NutritionService, workoutService *service.WorkoutService) *Handler {
	return &Handler{
		ctx:              ctx,
		db:               db,
		nutritionService: nutritionService,
		workoutService:   workoutService,
		sessions:         NewSessionManager(db),
	}
}

func (h *Handler) HandleMessage(message *tgbotapi.Message) string {
	if !message.IsCommand() {
		if mappedCommand := mapMainMenuTextToCommand(message.Text); mappedCommand != "" {
			return h.handleCommand(message, mappedCommand)
		}
		return h.handleFlowMessage(message)
	}
	return h.handleCommand(message, message.Command())
}

func (h *Handler) HandleCallbackQuery(callback *tgbotapi.CallbackQuery) (string, int64) {
	chatID := callback.From.ID
	if callback.Message != nil && callback.Message.Chat != nil {
		chatID = callback.Message.Chat.ID
	}
	log.Printf("callback received: action=%s chat=%d user=%d", callback.Data, chatID, callback.From.ID)
	response := h.handleControlAction(chatID, callback.From.ID, callback.Data)
	return response, chatID
}

func (h *Handler) MainMenuKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return mainMenuKeyboard()
}

func botCommands() []tgbotapi.BotCommand {
	return []tgbotapi.BotCommand{
		{Command: "start", Description: "Старт"},
		{Command: "help", Description: "Помощь"},
		{Command: "plan", Description: "План питания"},
		{Command: "intake", Description: "Прием питания"},
		{Command: "wplan", Description: "План тренировки"},
		{Command: "wintake", Description: "Лог тренировки"},
		{Command: "done", Description: "Завершить шаг"},
		{Command: "back", Description: "Шаг назад"},
		{Command: "skip", Description: "Пропустить шаг"},
		{Command: "cancel", Description: "Отменить сценарий"},
	}
}

func RegisterCommands(bot *tgbotapi.BotAPI) error {
	setCommands := tgbotapi.NewSetMyCommands(botCommands()...)
	_, err := bot.Request(setCommands)
	return err
}

func mapMainMenuTextToCommand(text string) string {
	switch strings.TrimSpace(text) {
	case "🏋️ Начать тренировку":
		return "wintake"
	case "🧩 План тренировки":
		return "wplan"
	case "🍽 План питания":
		return "plan"
	case "✅ Прием пищи/добавок":
		return "intake"
	case "ℹ️ Помощь":
		return "help"
	default:
		return ""
	}
}

func (h *Handler) handleCommand(message *tgbotapi.Message, command string) string {
	switch command {
	case "cancel":
		_ = h.sessions.Clear(h.ctx, message.Chat.ID)
		return "Текущий сценарий отменен."
	case "done":
		return h.handleControlAction(message.Chat.ID, message.From.ID, "done")
	case "back":
		return h.handleControlAction(message.Chat.ID, message.From.ID, "back")
	case "skip":
		return h.handleControlAction(message.Chat.ID, message.From.ID, "skip")
	case "start":
		return h.handleStart(message)
	case "help":
		return helpMessage()
	case "plan":
		_, err := h.sessions.Start(h.ctx, message.Chat.ID, flowPlan)
		if err != nil {
			return fmt.Sprintf("ошибка: %v", err)
		}
		return "Создание плана питания.\nШаг 1/5: введи калории (например 2200)"
	case "intake":
		session, err := h.sessions.Start(h.ctx, message.Chat.ID, flowIntake)
		if err != nil {
			return fmt.Sprintf("ошибка: %v", err)
		}
		if user, userErr := h.getOrCreateUser(message); userErr == nil {
			if nutrition, nutritionErr := h.db.ReadLatestNutritionByUserID(h.ctx, user.ID); nutritionErr == nil {
				if additives, addErr := h.db.ReadAllFoodAdditivesByNutritionId(h.ctx, nutrition.ID); addErr == nil {
					session.AvailableAdditives = additives
				}
			}
		}
		_ = h.sessions.Save(h.ctx, message.Chat.ID)
		return "Добавление приема по питанию.\nШаг 1/5: введи калории за прием (например 500)"
	case "wplan":
		_, err := h.sessions.Start(h.ctx, message.Chat.ID, flowWPlan)
		if err != nil {
			return fmt.Sprintf("ошибка: %v", err)
		}
		return "Создание плана тренировки.\nШаг 1/3: введи название плана (например Силовой сплит)"
	case "wintake":
		user, err := h.getOrCreateUser(message)
		if err != nil {
			return fmt.Sprintf("ошибка: %v", err)
		}
		workoutPlan, err := h.db.ReadLatestWorkoutPlanByUserID(h.ctx, user.ID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return "План тренировки не найден. Сначала создай его через /wplan"
			}
			return fmt.Sprintf("ошибка: %v", err)
		}
		exercises, err := h.db.ReadWorkoutExercisesByPlanID(h.ctx, workoutPlan.ID)
		if err != nil {
			return fmt.Sprintf("ошибка: %v", err)
		}
		if len(exercises) == 0 {
			return "В плане нет упражнений. Добавь их через /wplan"
		}
		session, err := h.sessions.Start(h.ctx, message.Chat.ID, flowWIntake)
		if err != nil {
			return fmt.Sprintf("ошибка: %v", err)
		}
		session.WorkoutDay.WorkoutPlanID = workoutPlan.ID
		session.WorkoutDay.Date = time.Now()
		session.AllExercises = exercises
		session.AvailableWorkoutDays = extractWorkoutDays(exercises)
		session.PrevSetByExercise = map[int64]model.WorkoutSet{}
		session.NextSetNumber = map[int64]int64{}
		session.LastSetByExercise = map[int64]model.WorkoutSet{}
		if len(session.AvailableWorkoutDays) == 1 {
			day := session.AvailableWorkoutDays[0]
			h.prepareSelectedWorkoutDay(session, day)
			_ = h.sessions.Save(h.ctx, message.Chat.ID)
			return fmt.Sprintf("Логирование тренировки начато. День: %s.\n%s", day, promptForStep(session))
		}
		session.Step = 0
		_ = h.sessions.Save(h.ctx, message.Chat.ID)
		return "Логирование тренировки начато.\nВыбери день тренировки кнопкой."
	default:
		return helpMessage()
	}
}

func (h *Handler) handleControlAction(chatID int64, fromID int64, action string) string {
	session, err := h.sessions.Get(h.ctx, chatID)
	if err != nil {
		return fmt.Sprintf("ошибка: %v", err)
	}
	if session == nil {
		return "Нет активного сценария. Запусти /plan, /intake, /wplan или /wintake."
	}

	synthetic := &tgbotapi.Message{
		Chat: &tgbotapi.Chat{ID: chatID},
		From: &tgbotapi.User{ID: fromID},
	}

	saveAfter := true
	defer func() {
		if saveAfter {
			_ = h.sessions.Save(h.ctx, chatID)
		}
	}()

	switch action {
	case "cancel":
		saveAfter = false
		_ = h.sessions.Clear(h.ctx, chatID)
		return "Текущий сценарий отменен."
	case "back":
		if session.Step > 1 {
			session.Step--
		}
		return promptForStep(session)
	case "skip":
		switch session.Flow {
		case flowWPlan:
			if session.Step == 2 {
				synthetic.Text = "-"
				return h.handleFlowMessage(synthetic)
			}
		case flowPlan:
			if session.Step == 8 {
				synthetic.Text = "caps"
				return h.handleFlowMessage(synthetic)
			}
		}
		return "На этом шаге пропуск недоступен."
	case "done":
		synthetic.Text = "/done"
		return h.handleFlowMessage(synthetic)
	case "plan_add":
		if session.Flow != flowPlan || session.Step != 5 {
			return "Добавление доступно только на шаге добавок плана питания."
		}
		session.Step = 6
		return "Добавка: шаг 1/3 — введи название (например creatine)"
	case "intake_add":
		if session.Flow != flowIntake || session.Step != 5 {
			return "Добавление доступно только на шаге добавок приема."
		}
		session.Step = 6
		return "Добавка к приему: шаг 1/2 — выбери кнопкой или введи id"
	case "wplan_add":
		if session.Flow != flowWPlan || session.Step != 3 {
			return "Добавление доступно на шаге упражнений в /wplan."
		}
		session.Step = 4
		return "Упражнение: шаг 1/5 — введи день сплита"
	case "wplan_finish":
		if session.Flow != flowWPlan || session.Step != 3 {
			return "Сейчас нельзя завершить план."
		}
		synthetic.Text = "/done"
		return h.handleFlowMessage(synthetic)
	case "wintake_finish":
		if session.Flow != flowWIntake || session.Step != 1 {
			return "Сейчас нельзя завершить тренировку."
		}
		synthetic.Text = "/done"
		return h.handleFlowMessage(synthetic)
	default:
		if strings.HasPrefix(action, "wintake_day_idx:") {
			if session.Flow != flowWIntake || session.Step != 0 {
				return "Выбор дня сейчас недоступен."
			}
			indexPart := strings.TrimPrefix(action, "wintake_day_idx:")
			dayIndex, parseErr := strconv.Atoi(indexPart)
			if parseErr != nil || dayIndex < 0 || dayIndex >= len(session.AvailableWorkoutDays) {
				return "Некорректный день тренировки"
			}
			day := session.AvailableWorkoutDays[dayIndex]
			if strings.TrimSpace(day) == "" {
				return "Некорректный день тренировки"
			}
			if !h.prepareSelectedWorkoutDay(session, day) {
				return "День тренировки не найден в плане"
			}
			return fmt.Sprintf("Выбран день: %s. %s", day, promptForStep(session))
		}
		if strings.HasPrefix(action, "wintake_select:") {
			if session.Flow != flowWIntake || session.Step != 1 {
				return "Выбор упражнения сейчас недоступен."
			}
			idPart := strings.TrimPrefix(action, "wintake_select:")
			exerciseID, parseErr := strconv.ParseInt(idPart, 10, 64)
			if parseErr != nil || exerciseID <= 0 {
				return "Некорректный id упражнения"
			}
			if !isExerciseAllowed(session.Exercises, exerciseID) {
				return "Это упражнение не относится к текущему плану"
			}
			session.SelectedExerciseID = exerciseID
			session.Step = 2
			name := exerciseNameByID(session.Exercises, exerciseID)
			progress := h.exerciseProgressLine(session, exerciseID)
			history := h.exerciseHistoryLine(exerciseID)
			return fmt.Sprintf("Выбрано: %s.\n%s\n%s\nВведи повторения (или жми кнопку).", name, progress, history)
		}
		if strings.HasPrefix(action, "wintake_reps:") {
			if session.Flow != flowWIntake || session.Step != 2 {
				return "Сейчас нельзя выбрать повторения кнопкой."
			}
			repsPart := strings.TrimPrefix(action, "wintake_reps:")
			reps, parseErr := strconv.ParseInt(repsPart, 10, 64)
			if parseErr != nil || reps <= 0 {
				return "Некорректное значение повторений"
			}
			session.TempReps = reps
			session.Step = 3
			return promptForStep(session)
		}
		if strings.HasPrefix(action, "wintake_weight:") {
			if session.Flow != flowWIntake || session.Step != 3 {
				return "Сейчас нельзя выбрать вес кнопкой."
			}
			weightPart := strings.TrimPrefix(action, "wintake_weight:")
			synthetic.Text = weightPart
			return h.handleFlowMessage(synthetic)
		}
		if action == "wintake_repeat" {
			if session.Flow != flowWIntake {
				return "Повтор доступен только в /wintake"
			}
			if session.SelectedExerciseID == 0 {
				return "Сначала выбери упражнение"
			}
			lastSet, ok := session.LastSetByExercise[session.SelectedExerciseID]
			if !ok {
				return "Для этого упражнения нет прошлого подхода"
			}
			setNumber := session.NextSetNumber[session.SelectedExerciseID]
			if setNumber == 0 {
				setNumber = 1
			}
			clone := model.WorkoutSet{
				WorkoutExerciseID: session.SelectedExerciseID,
				SetNumber:         setNumber,
				Reps:              lastSet.Reps,
				Weight:            lastSet.Weight,
			}
			session.WorkoutSets = append(session.WorkoutSets, clone)
			session.LastSetByExercise[session.SelectedExerciseID] = clone
			session.NextSetNumber[session.SelectedExerciseID] = setNumber + 1
			session.Step = 1
			return fmt.Sprintf("Повторён прошлый подход: %d повторений, вес %d", clone.Reps, clone.Weight)
		}
		if action == "wintake_confirm_weight" {
			if session.Flow != flowWIntake || session.Step != 4 {
				return "Сейчас нечего подтверждать"
			}
			return h.appendWorkoutSetFromSession(session, session.TempWeight)
		}
		if action == "wintake_edit_weight" {
			if session.Flow != flowWIntake || session.Step != 4 {
				return "Сейчас нечего редактировать"
			}
			session.Step = 3
			return promptForStep(session)
		}
		if action == "wintake_switch_exercise" {
			if session.Flow != flowWIntake {
				return "Переключение доступно только в /wintake"
			}
			session.Step = 1
			return "Выбери другое упражнение"
		}
		if action == "wintake_repeat_day" {
			if session.Flow != flowWIntake || session.Step != 1 {
				return "Повтор предыдущего дня сейчас недоступен"
			}
			if len(session.PreviousDaySets) == 0 {
				return "Нет прошлой тренировки для выбранного дня"
			}
			session.WorkoutSets = make([]model.WorkoutSet, 0, len(session.PreviousDaySets))
			for _, prevSet := range session.PreviousDaySets {
				setNumber := session.NextSetNumber[prevSet.WorkoutExerciseID]
				if setNumber == 0 {
					setNumber = 1
				}
				clone := model.WorkoutSet{
					WorkoutExerciseID: prevSet.WorkoutExerciseID,
					SetNumber:         setNumber,
					Reps:              prevSet.Reps,
					Weight:            prevSet.Weight,
				}
				session.WorkoutSets = append(session.WorkoutSets, clone)
				session.LastSetByExercise[clone.WorkoutExerciseID] = clone
				session.NextSetNumber[clone.WorkoutExerciseID] = setNumber + 1
			}
			session.Step = 1
			return "Подходы прошлой тренировки дня добавлены в текущую сессию"
		}
		if strings.HasPrefix(action, "intake_pick_add:") {
			if session.Flow != flowIntake || session.Step != 6 {
				return "Выбор добавки сейчас недоступен"
			}
			idPart := strings.TrimPrefix(action, "intake_pick_add:")
			additiveID, parseErr := strconv.ParseInt(idPart, 10, 64)
			if parseErr != nil || additiveID <= 0 {
				return "Некорректный id добавки"
			}
			session.TempID = additiveID
			session.Step = 7
			return promptForStep(session)
		}
		if action == "wintake_delete_last" {
			if session.Flow != flowWIntake {
				return "Удаление доступно только в /wintake"
			}
			if len(session.WorkoutSets) == 0 {
				return "Подходов для удаления пока нет"
			}
			removed := session.WorkoutSets[len(session.WorkoutSets)-1]
			session.WorkoutSets = session.WorkoutSets[:len(session.WorkoutSets)-1]
			h.rebuildExerciseCounters(session, removed.WorkoutExerciseID)
			session.Step = 1
			return fmt.Sprintf("Удален последний подход: %s, подход %d", exerciseNameByID(session.Exercises, removed.WorkoutExerciseID), removed.SetNumber)
		}
		return "Неизвестное действие."
	}
}

func (h *Handler) rebuildExerciseCounters(session *chatSession, exerciseID int64) {
	var maxSet int64
	var last model.WorkoutSet
	found := false

	for _, workoutSet := range session.WorkoutSets {
		if workoutSet.WorkoutExerciseID != exerciseID {
			continue
		}
		found = true
		if workoutSet.SetNumber > maxSet {
			maxSet = workoutSet.SetNumber
		}
		last = workoutSet
	}

	if session.NextSetNumber == nil {
		session.NextSetNumber = make(map[int64]int64)
	}
	if session.LastSetByExercise == nil {
		session.LastSetByExercise = make(map[int64]model.WorkoutSet)
	}

	if !found {
		session.NextSetNumber[exerciseID] = 1
		delete(session.LastSetByExercise, exerciseID)
		return
	}

	session.NextSetNumber[exerciseID] = maxSet + 1
	session.LastSetByExercise[exerciseID] = last
}

func exerciseNameByID(exercises []model.WorkoutExercise, id int64) string {
	for _, exercise := range exercises {
		if exercise.ID == id {
			return exercise.Name
		}
	}
	return fmt.Sprintf("Упражнение #%d", id)
}

func isExerciseAllowed(exercises []model.WorkoutExercise, id int64) bool {
	for _, exercise := range exercises {
		if exercise.ID == id {
			return true
		}
	}
	return false
}

func (h *Handler) handleStart(message *tgbotapi.Message) string {
	user, err := h.getOrCreateUser(message)
	if err != nil {
		return fmt.Sprintf("ошибка: %v", err)
	}

	return fmt.Sprintf("Привет! Пользователь зарегистрирован (id=%d).\n%s", user.ID, helpMessage())
}

func (h *Handler) getOrCreateUser(message *tgbotapi.Message) (model.User, error) {
	name := fmt.Sprintf("tg:%d", message.From.ID)
	return h.db.GetOrCreateUserByName(h.ctx, name)
}

func extractWorkoutDays(exercises []model.WorkoutExercise) []string {
	seen := map[string]bool{}
	days := make([]string, 0)
	for _, exercise := range exercises {
		day := strings.TrimSpace(exercise.SplitDay)
		if day == "" {
			day = "Общий день"
		}
		if seen[day] {
			continue
		}
		seen[day] = true
		days = append(days, day)
	}
	return days
}

func (h *Handler) prepareSelectedWorkoutDay(session *chatSession, day string) bool {
	dayExercises := make([]model.WorkoutExercise, 0)
	for _, exercise := range session.AllExercises {
		currentDay := strings.TrimSpace(exercise.SplitDay)
		if currentDay == "" {
			currentDay = "Общий день"
		}
		if currentDay == day {
			dayExercises = append(dayExercises, exercise)
		}
	}
	if len(dayExercises) == 0 {
		return false
	}
	session.SelectedDay = day
	session.Exercises = dayExercises
	session.SelectedExerciseID = 0
	session.Step = 1
	session.WorkoutSets = []model.WorkoutSet{}
	session.NextSetNumber = make(map[int64]int64, len(dayExercises))
	session.LastSetByExercise = make(map[int64]model.WorkoutSet, len(dayExercises))
	for _, exercise := range dayExercises {
		session.NextSetNumber[exercise.ID] = 1
	}
	prevSets, err := h.db.ReadPreviousWorkoutSetsByPlanAndDay(h.ctx, session.WorkoutDay.WorkoutPlanID, day, session.WorkoutDay.Date)
	if err == nil {
		session.PreviousDaySets = prevSets
		session.PrevSetByExercise = map[int64]model.WorkoutSet{}
		for _, setItem := range prevSets {
			if _, ok := session.PrevSetByExercise[setItem.WorkoutExerciseID]; !ok {
				session.PrevSetByExercise[setItem.WorkoutExerciseID] = setItem
			}
		}
	}
	return true
}

func (h *Handler) exerciseProgressLine(session *chatSession, exerciseID int64) string {
	exercise := exerciseByID(session.Exercises, exerciseID)
	if exercise.ID == 0 {
		return "Прогресс: 0/0"
	}
	completed := completedSetsForExercise(session.WorkoutSets, exerciseID)
	return fmt.Sprintf("Прогресс упражнения: %d/%d подходов", completed, exercise.TargetSets)
}

func (h *Handler) exerciseHistoryLine(exerciseID int64) string {
	if h.db == nil {
		return "История: нет данных"
	}
	history, err := h.db.ReadRecentWorkoutHistoryByExerciseID(h.ctx, exerciseID, 3)
	if err != nil || len(history) == 0 {
		return "История: нет данных"
	}
	parts := make([]string, 0, len(history))
	for _, item := range history {
		parts = append(parts, fmt.Sprintf("%s: %d×%d", item.Date.Format("02.01"), item.Reps, item.Weight))
	}
	return "История: " + strings.Join(parts, "; ")
}

func exerciseByID(exercises []model.WorkoutExercise, id int64) model.WorkoutExercise {
	for _, exercise := range exercises {
		if exercise.ID == id {
			return exercise
		}
	}
	return model.WorkoutExercise{}
}

func (h *Handler) appendWorkoutSetFromSession(session *chatSession, weight int64) string {
	setNumber := session.NextSetNumber[session.SelectedExerciseID]
	if setNumber == 0 {
		setNumber = 1
	}
	workoutSet := model.WorkoutSet{
		WorkoutExerciseID: session.SelectedExerciseID,
		SetNumber:         setNumber,
		Reps:              session.TempReps,
		Weight:            weight,
		WorkoutDailyID:    session.WorkoutDay.ID,
	}
	session.WorkoutSets = append(session.WorkoutSets, workoutSet)
	session.LastSetByExercise[session.SelectedExerciseID] = workoutSet
	session.NextSetNumber[session.SelectedExerciseID] = setNumber + 1

	exercise := exerciseByID(session.Exercises, session.SelectedExerciseID)
	exerciseDone := completedSetsForExercise(session.WorkoutSets, session.SelectedExerciseID)
	if exercise.TargetSets > 0 && exerciseDone < exercise.TargetSets {
		session.Step = 2
	} else {
		session.Step = 1
	}
	session.TempWeight = 0

	dayDone, dayTarget := dayProgress(session)
	return fmt.Sprintf(
		"Подход сохранён: %s, подход %d, %d повторений, вес %d. Прогресс упражнения: %d/%d. Прогресс дня %s: %d/%d.",
		exerciseNameByID(session.Exercises, workoutSet.WorkoutExerciseID),
		workoutSet.SetNumber,
		workoutSet.Reps,
		workoutSet.Weight,
		exerciseDone,
		exercise.TargetSets,
		session.SelectedDay,
		dayDone,
		dayTarget,
	)
}

func dayProgress(session *chatSession) (int64, int64) {
	var done int64
	for range session.WorkoutSets {
		done++
	}
	var target int64
	for _, exercise := range session.Exercises {
		target += exercise.TargetSets
	}
	return done, target
}
