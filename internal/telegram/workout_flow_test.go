package telegram

import (
	"context"
	"strings"
	"testing"

	"tgbot/internal/model"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func newTestHandler(chatID int64, session *chatSession) *Handler {
	sessions := NewSessionManager(nil)
	sessions.byChat[chatID] = session
	return &Handler{
		ctx:      context.Background(),
		sessions: sessions,
	}
}

func TestHandleControlAction_RepeatLastSet(t *testing.T) {
	chatID := int64(101)
	exerciseID := int64(11)
	session := &chatSession{
		Flow:               flowWIntake,
		Step:               1,
		SelectedExerciseID: exerciseID,
		Exercises: []model.WorkoutExercise{
			{ID: exerciseID, Name: "Жим"},
		},
		WorkoutSets: []model.WorkoutSet{
			{WorkoutExerciseID: exerciseID, SetNumber: 1, Reps: 10, Weight: 40},
		},
		NextSetNumber: map[int64]int64{exerciseID: 2},
		LastSetByExercise: map[int64]model.WorkoutSet{
			exerciseID: {WorkoutExerciseID: exerciseID, SetNumber: 1, Reps: 10, Weight: 40},
		},
	}
	h := newTestHandler(chatID, session)

	response := h.handleControlAction(chatID, 1, "wintake_repeat")
	if !strings.Contains(response, "Повторён прошлый подход") {
		t.Fatalf("unexpected response: %s", response)
	}

	if got := len(session.WorkoutSets); got != 2 {
		t.Fatalf("unexpected sets length: got=%d want=2", got)
	}
	last := session.WorkoutSets[1]
	if last.SetNumber != 2 || last.Reps != 10 || last.Weight != 40 {
		t.Fatalf("unexpected repeated set: %+v", last)
	}
	if session.NextSetNumber[exerciseID] != 3 {
		t.Fatalf("unexpected next set number: got=%d want=3", session.NextSetNumber[exerciseID])
	}
}

func TestHandleControlAction_DeleteLastSet(t *testing.T) {
	chatID := int64(102)
	exerciseID := int64(12)
	session := &chatSession{
		Flow:               flowWIntake,
		Step:               1,
		SelectedExerciseID: exerciseID,
		Exercises: []model.WorkoutExercise{
			{ID: exerciseID, Name: "Тяга"},
		},
		WorkoutSets: []model.WorkoutSet{
			{WorkoutExerciseID: exerciseID, SetNumber: 1, Reps: 12, Weight: 50},
			{WorkoutExerciseID: exerciseID, SetNumber: 2, Reps: 10, Weight: 55},
		},
		NextSetNumber: map[int64]int64{exerciseID: 3},
		LastSetByExercise: map[int64]model.WorkoutSet{
			exerciseID: {WorkoutExerciseID: exerciseID, SetNumber: 2, Reps: 10, Weight: 55},
		},
	}
	h := newTestHandler(chatID, session)

	response := h.handleControlAction(chatID, 1, "wintake_delete_last")
	if !strings.Contains(response, "Удален последний подход") {
		t.Fatalf("unexpected response: %s", response)
	}
	if got := len(session.WorkoutSets); got != 1 {
		t.Fatalf("unexpected sets length: got=%d want=1", got)
	}
	if session.NextSetNumber[exerciseID] != 2 {
		t.Fatalf("unexpected next set number: got=%d want=2", session.NextSetNumber[exerciseID])
	}
	if session.LastSetByExercise[exerciseID].SetNumber != 1 {
		t.Fatalf("unexpected last set pointer: %+v", session.LastSetByExercise[exerciseID])
	}
}

func TestHandleWorkoutIntakeFlow_SaveSetStep3(t *testing.T) {
	session := &chatSession{
		Flow:               flowWIntake,
		Step:               3,
		SelectedExerciseID: 21,
		TempReps:           8,
		Exercises: []model.WorkoutExercise{
			{ID: 21, Name: "Присед"},
		},
		NextSetNumber:     map[int64]int64{21: 1},
		LastSetByExercise: map[int64]model.WorkoutSet{},
	}
	h := &Handler{ctx: context.Background()}
	message := &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 1}}

	response := h.handleWorkoutIntakeFlow(message, session, "40")
	if !strings.Contains(response, "Подход сохранён") {
		t.Fatalf("unexpected response: %s", response)
	}
	if session.Step != 1 {
		t.Fatalf("unexpected step: got=%d want=1", session.Step)
	}
	if got := len(session.WorkoutSets); got != 1 {
		t.Fatalf("unexpected sets length: got=%d want=1", got)
	}
	saved := session.WorkoutSets[0]
	if saved.SetNumber != 1 || saved.Reps != 8 || saved.Weight != 40 || saved.WorkoutExerciseID != 21 {
		t.Fatalf("unexpected saved set: %+v", saved)
	}
	if session.NextSetNumber[21] != 2 {
		t.Fatalf("unexpected next set number: got=%d want=2", session.NextSetNumber[21])
	}
}

func TestHandleControlAction_SelectExerciseNotAllowed(t *testing.T) {
	chatID := int64(103)
	session := &chatSession{
		Flow: flowWIntake,
		Step: 1,
		Exercises: []model.WorkoutExercise{
			{ID: 1, Name: "Жим"},
		},
	}
	h := newTestHandler(chatID, session)

	response := h.handleControlAction(chatID, 1, "wintake_select:999")
	if !strings.Contains(response, "не относится к текущему плану") {
		t.Fatalf("unexpected response: %s", response)
	}
	if session.SelectedExerciseID != 0 {
		t.Fatalf("unexpected selected exercise id: got=%d want=0", session.SelectedExerciseID)
	}
	if session.Step != 1 {
		t.Fatalf("unexpected step: got=%d want=1", session.Step)
	}
}
