package main

import (
	"database/sql"

	_ "github.com/lib/pq"
)

type Storager interface {
	CreateAccount(*Account) error
	DeleteAccount(int) error
	UpdateAccount(*Account) error
	GetAccountByID(int) (*Account, error)
}

type PostgresStore struct {
	db *sql.DB
}

func NewPostgrestStore() (*PostgresStore, error) {
	connStr := "user=postgres dbname=postgres password=gobank sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresStore{
		db: db,
	}, nil
}

func (s *PostgresStore) CreateAccount(account *Account) error { return nil }

func (s *PostgresStore) DeleteAccount(id int) error { return nil }

func (s *PostgresStore) UpdateAccount(account *Account) error { return nil }

func (s *PostgresStore) GetAccountByID(id int) (*Account, error) { return &Account{}, nil }
