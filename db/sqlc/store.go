package db

import (
	"context"
	"database/sql"
	"fmt"
)

type Store interface {
	Querier
	ExecuteTx(ctx context.Context, fn func(*Queries) (any, error)) (any, error)
}

type QueryStore interface {
	Querier
}

type SQLStore struct {
	*Queries
	DB *sql.DB
}

func NewStore(db *sql.DB) Store {
	return &SQLStore{
		Queries: New(db),
		DB:      db,
	}
}

func (store *SQLStore) ExecuteTx(ctx context.Context, fn func(*Queries) (any, error)) (any, error) {
	tx, err := store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	q := New(tx)
	data, err := fn(q)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return nil, fmt.Errorf("tx err: %v, rb err: %v", err, rbErr)
		}
		return nil, err
	}

	return data, tx.Commit()
}
