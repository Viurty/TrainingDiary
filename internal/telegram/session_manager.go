package telegram

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"tgbot/internal/repository"
)

var errNoSession = errors.New("no active session")

type SessionManager struct {
	repo   *repository.DBX
	mu     sync.Mutex
	byChat map[int64]*chatSession
}

func NewSessionManager(repo *repository.DBX) *SessionManager {
	return &SessionManager{
		repo:   repo,
		byChat: make(map[int64]*chatSession),
	}
}

func (s *SessionManager) Start(ctx context.Context, chatID int64, flow flowType) (*chatSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session := &chatSession{Flow: flow, Step: 1}
	s.byChat[chatID] = session
	if err := s.persistLocked(ctx, chatID); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *SessionManager) Get(ctx context.Context, chatID int64) (*chatSession, error) {
	s.mu.Lock()
	if session, ok := s.byChat[chatID]; ok {
		s.mu.Unlock()
		return session, nil
	}
	repo := s.repo
	s.mu.Unlock()

	if s.repo == nil {
		return nil, nil
	}

	stored, err := repo.ReadTelegramSession(ctx, chatID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	var session chatSession
	if err := json.Unmarshal(stored.Payload, &session); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if cached, ok := s.byChat[chatID]; ok {
		return cached, nil
	}
	s.byChat[chatID] = &session
	return &session, nil
}

func (s *SessionManager) Save(ctx context.Context, chatID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.persistLocked(ctx, chatID)
}

func (s *SessionManager) Clear(ctx context.Context, chatID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.byChat, chatID)
	if s.repo == nil {
		return nil
	}
	return s.repo.DeleteTelegramSession(ctx, chatID)
}

func (s *SessionManager) persistLocked(ctx context.Context, chatID int64) error {
	session, ok := s.byChat[chatID]
	if !ok {
		return errNoSession
	}

	payload, err := json.Marshal(session)
	if err != nil {
		return err
	}
	if s.repo == nil {
		return nil
	}
	return s.repo.UpsertTelegramSession(ctx, chatID, payload)
}
