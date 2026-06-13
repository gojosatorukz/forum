package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"forum/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserRepo struct {
	DB *sql.DB
}

func (ur *UserRepo) Create(ctx context.Context, name, email, password string) (*models.Session, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	result, err := ur.DB.ExecContext(ctx,
		"INSERT INTO users (username, email, password) VALUES (?, ?, ?)",
		name, email, string(hash),
	)
	if err != nil {
		return nil, err
	}
	lastId, _ := result.LastInsertId()
	return ur.CreateSession(ctx, int(lastId))
}

func (ur *UserRepo) fetchUser(ctx context.Context, condition string, arg any) (*models.User, string, error) {
	query := fmt.Sprintf("SELECT id, username, email, password FROM users WHERE %s = ? LIMIT 1", condition)
	user := &models.User{}
	hash := ""
	err := ur.DB.QueryRowContext(ctx, query, arg).Scan(&user.Id, &user.Username, &user.Email, &hash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", nil
		}
		return nil, "", err
	}
	return user, hash, nil
}

func (ur *UserRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	user, _, err := ur.fetchUser(ctx, "id", id)
	return user, err
}

func (ur *UserRepo) Login(ctx context.Context, identifier, password string) (*models.User, *models.Session, error) {
	user, hash, err := ur.fetchUser(ctx, "email", identifier)
	if err != nil {
		return nil, nil, err
	}
	if user == nil {
		user, hash, err = ur.fetchUser(ctx, "username", identifier)
		if err != nil {
			return nil, nil, err
		}
	}
	if user == nil {
		return nil, nil, errors.New("invalid credentials")
	}
	if err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	// Invalidate all previous sessions for this user (one active session policy)
	ur.DB.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", user.Id)

	session, err := ur.CreateSession(ctx, user.Id)
	if err != nil {
		return nil, nil, err
	}
	return user, session, nil
}

const timeLayout = "2006-01-02 15:04:05"

func (ur *UserRepo) CreateSession(ctx context.Context, userId int) (*models.Session, error) {
	token := uuid.New().String()
	expiresAt := time.Now().UTC().Add(time.Hour * 24 * 7)
	_, err := ur.DB.ExecContext(ctx,
		"INSERT INTO sessions (user_id, token, expires_at) VALUES (?, ?, ?)",
		userId, token, expiresAt.Format(timeLayout),
	)
	if err != nil {
		return nil, err
	}
	return &models.Session{Token: token, UserId: userId, ExpiresAt: expiresAt}, nil
}

func (ur *UserRepo) GetUserByCookie(ctx context.Context, token string) (*models.User, error) {
	query := `
		SELECT u.id, u.username, u.email
		FROM users u
		JOIN sessions s ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > ?
		LIMIT 1`

	user := &models.User{}
	err := ur.DB.QueryRowContext(ctx, query, token, time.Now().UTC().Format(timeLayout)).Scan(&user.Id, &user.Username, &user.Email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (ur *UserRepo) DeleteSession(ctx context.Context, token string) error {
	_, err := ur.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token = ?", token)
	return err
}
