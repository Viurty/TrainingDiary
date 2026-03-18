package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type DBX struct {
	dbx *sqlx.DB
	tx  *sqlx.Tx
}

func NewDBX(dbx *sqlx.DB) *DBX {
	return &DBX{dbx: dbx}
}

func (d *DBX) Close() error {
	if d.tx != nil {
		return nil
	}
	return d.dbx.Close()
}

func (d *DBX) BeginTxx(ctx context.Context, opts *sql.TxOptions) (*DBX, error) {
	tx, err := d.dbx.BeginTxx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &DBX{dbx: d.dbx, tx: tx}, nil
}

func (d *DBX) Commit() error {
	if d.tx == nil {
		return nil
	}
	return d.tx.Commit()
}

func (d *DBX) Rollback() error {
	if d.tx == nil {
		return nil
	}
	return d.tx.Rollback()
}

func (d *DBX) queryer() sqlx.QueryerContext {
	if d.tx != nil {
		return d.tx
	}
	return d.dbx
}

func (d *DBX) execer() sqlx.ExecerContext {
	if d.tx != nil {
		return d.tx
	}
	return d.dbx
}
