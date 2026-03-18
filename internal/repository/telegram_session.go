package repository

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

type TelegramSession struct {
	ChatID  int64  `db:"chat_id"`
	Payload []byte `db:"payload"`
}

func (d *DBX) UpsertTelegramSession(ctx context.Context, chatID int64, payload []byte) error {
	query := `
		INSERT INTO telegram_sessions (chat_id, payload, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (chat_id)
		DO UPDATE SET payload = EXCLUDED.payload, updated_at = NOW()`
	_, err := d.execer().ExecContext(ctx, query, chatID, payload)
	return err
}

func (d *DBX) ReadTelegramSession(ctx context.Context, chatID int64) (TelegramSession, error) {
	query := `SELECT chat_id, payload FROM telegram_sessions WHERE chat_id = $1`
	var session TelegramSession
	err := sqlx.GetContext(ctx, d.queryer(), &session, query, chatID)
	if err != nil {
		return TelegramSession{}, err
	}
	return session, nil
}

func (d *DBX) DeleteTelegramSession(ctx context.Context, chatID int64) error {
	query := `DELETE FROM telegram_sessions WHERE chat_id = $1`
	_, err := d.execer().ExecContext(ctx, query, chatID)
	return err
}

func (d *DBX) DeleteExpiredTelegramSessions(ctx context.Context, cutoff time.Time) (int64, error) {
	query := `DELETE FROM telegram_sessions WHERE updated_at < $1`
	result, err := d.execer().ExecContext(ctx, query, cutoff)
	if err != nil {
		return 0, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return rows, nil
}
