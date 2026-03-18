package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tgbot/internal/model"
	"tgbot/internal/repository"
	"tgbot/internal/service"
)

type Server struct {
	db               *repository.DBX
	nutritionService *service.NutritionService
	workoutService   *service.WorkoutService
}

func NewServer(db *repository.DBX, nutritionService *service.NutritionService, workoutService *service.WorkoutService) *Server {
	return &Server{db: db, nutritionService: nutritionService, workoutService: workoutService}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/api/v1/nutrition/plans", s.handleCreateNutritionPlan)
	mux.HandleFunc("/api/v1/nutrition/intake", s.handleNutritionIntake)
	mux.HandleFunc("/api/v1/workouts/plans", s.handleCreateWorkoutPlan)
	mux.HandleFunc("/api/v1/workouts/intake", s.handleWorkoutIntake)
	mux.HandleFunc("/api/v1/users/", s.handleUserSummary)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type createNutritionPlanRequest struct {
	UserID       int64                `json:"user_id"`
	Kkal         int64                `json:"kkal"`
	Protein      int64                `json:"protein"`
	Carbohydrate int64                `json:"carbohydrate"`
	Fat          int64                `json:"fat"`
	Additives    []model.FoodAdditive `json:"additives"`
}

func (s *Server) handleCreateNutritionPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req createNutritionPlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	plan, additives, err := s.nutritionService.CreateNutritionPlan(r.Context(), model.Nutrition{
		UserID: req.UserID, Kkal: req.Kkal, Protein: req.Protein, Carbohydrate: req.Carbohydrate, Fat: req.Fat,
	}, req.Additives)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"plan": plan, "additives": additives})
}

type nutritionIntakeRequest struct {
	UserID       int64                     `json:"user_id"`
	Date         time.Time                 `json:"date"`
	Kkal         int64                     `json:"kkal"`
	Protein      int64                     `json:"protein"`
	Carbohydrate int64                     `json:"carbohydrate"`
	Fat          int64                     `json:"fat"`
	Additives    []model.FoodAdditiveDaily `json:"additives"`
}

func (s *Server) handleNutritionIntake(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req nutritionIntakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	nutrition, err := s.db.ReadLatestNutritionByUserID(r.Context(), req.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "nutrition plan not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	daily, additives, err := s.nutritionService.AddDailyIntake(r.Context(), model.NutritionDaily{
		NutritionID:  nutrition.ID,
		Date:         req.Date,
		Kkal:         req.Kkal,
		Protein:      req.Protein,
		Carbohydrate: req.Carbohydrate,
		Fat:          req.Fat,
	}, req.Additives)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"daily": daily, "additives": additives})
}

type createWorkoutPlanRequest struct {
	UserID    int64                   `json:"user_id"`
	Name      string                  `json:"name"`
	Notes     string                  `json:"notes"`
	Exercises []model.WorkoutExercise `json:"exercises"`
}

func (s *Server) handleCreateWorkoutPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req createWorkoutPlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	plan, exercises, err := s.workoutService.CreateWorkoutPlan(r.Context(), model.WorkoutPlan{
		UserID: req.UserID,
		Name:   req.Name,
		Notes:  req.Notes,
	}, req.Exercises)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"plan": plan, "exercises": exercises})
}

type workoutIntakeRequest struct {
	UserID int64              `json:"user_id"`
	Date   time.Time          `json:"date"`
	Notes  string             `json:"notes"`
	Sets   []model.WorkoutSet `json:"sets"`
}

func (s *Server) handleWorkoutIntake(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req workoutIntakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	plan, err := s.db.ReadLatestWorkoutPlanByUserID(r.Context(), req.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "workout plan not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	daily, sets, err := s.workoutService.AddWorkoutIntake(r.Context(), model.WorkoutDaily{
		WorkoutPlanID: plan.ID,
		Date:          req.Date,
		Notes:         req.Notes,
	}, req.Sets)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"daily": daily, "sets": sets})
}

func (s *Server) handleUserSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !strings.HasSuffix(r.URL.Path, "/summary") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	userID, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || userID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	summary, status, err := s.buildUserSummary(r.Context(), userID)
	if err != nil {
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

type userSummaryResponse struct {
	User            model.User                `json:"user"`
	LatestNutrition *model.Nutrition          `json:"latest_nutrition,omitempty"`
	LatestWorkout   *model.WorkoutPlan        `json:"latest_workout,omitempty"`
	Exercises       []model.WorkoutExercise   `json:"exercises,omitempty"`
	TodayNutrition  *model.NutritionDaily     `json:"today_nutrition,omitempty"`
	TodayAdditives  []model.FoodAdditiveDaily `json:"today_additives,omitempty"`
	TodayWorkout    *model.WorkoutDaily       `json:"today_workout,omitempty"`
	TodaySets       []model.WorkoutSet        `json:"today_sets,omitempty"`
}

func (s *Server) buildUserSummary(ctx context.Context, userID int64) (userSummaryResponse, int, error) {
	user, err := s.db.ReadUser(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return userSummaryResponse{}, http.StatusNotFound, errors.New("user not found")
		}
		return userSummaryResponse{}, http.StatusInternalServerError, err
	}

	result := userSummaryResponse{User: user}
	if nutrition, err := s.db.ReadLatestNutritionByUserID(ctx, userID); err == nil {
		result.LatestNutrition = &nutrition
		if today, err := s.db.ReadNutritionDailyByNutritionIDAndDate(ctx, nutrition.ID, time.Now()); err == nil {
			result.TodayNutrition = &today
			if additives, err := s.db.ReadAllFoodAdditivesDailyByNutritionId(ctx, today.ID); err == nil {
				result.TodayAdditives = additives
			}
		}
	}
	if workout, err := s.db.ReadLatestWorkoutPlanByUserID(ctx, userID); err == nil {
		result.LatestWorkout = &workout
		if exercises, err := s.db.ReadWorkoutExercisesByPlanID(ctx, workout.ID); err == nil {
			result.Exercises = exercises
		}
		if daily, err := s.db.ReadWorkoutDailyByPlanIDAndDate(ctx, workout.ID, time.Now()); err == nil {
			result.TodayWorkout = &daily
			if sets, err := s.db.ReadWorkoutSetsByDailyID(ctx, daily.ID); err == nil {
				result.TodaySets = sets
			}
		}
	}

	return result, http.StatusOK, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
