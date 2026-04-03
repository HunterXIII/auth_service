package repo

import (
	"context"
	"database/sql"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Id            int64
	Email         string
	Password_hash []byte
}

type UsersRepository struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewUsersRepository(db *sql.DB, logger *slog.Logger) *UsersRepository {
	return &UsersRepository{
		db:     db,
		logger: logger,
	}
}

func (r *UsersRepository) CreateUser(ctx context.Context, email string, password string) (*User, error) {
	tx, _ := r.db.BeginTx(ctx, nil)
	defer tx.Rollback()

	password_hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	var id int64
	err := tx.QueryRowContext(ctx, "insert into users (email, password_hash) values ($1. $2) returning id", email, password_hash).Scan(&id)
	if err != nil {
		r.logger.Error("User wasn't created", "error", err)
		return nil, err
	}

	tx.Commit()
	r.logger.Info("User was created", "id", id)
	return &User{Id: id, Email: email, Password_hash: password_hash}, nil
}

func (r *UsersRepository) GetById(ctx context.Context, id int64) (*User, error) {
	tx, _ := r.db.BeginTx(ctx, nil)
	defer tx.Rollback()

	var user User
	err := tx.QueryRowContext(ctx, "select (id, email, password_hash) from users where id = $1", id).Scan(&user.Id, &user.Email, &user.Password_hash)
	if err != nil {
		r.logger.Error("User not found", "error", err)
		return nil, err
	}

	tx.Commit()
	return &user, nil
}

func (r *UsersRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	tx, _ := r.db.BeginTx(ctx, nil)
	defer tx.Rollback()

	var user User
	err := tx.QueryRowContext(ctx, "select (id, email, password_hash) from users where email = $1", email).Scan(&user.Id, &user.Email, &user.Password_hash)
	if err != nil {
		r.logger.Error("User not found", "error", err)
		return nil, err
	}

	tx.Commit()
	return &user, nil
}
