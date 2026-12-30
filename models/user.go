package models

import (
	"context"
	"database/sql"
	"errors"
	"houshold/db"
	"houshold/utils"
	"strings"
	"time"
)

type User struct {
	ID              int64      `json:"id"`
	FirstName       string     `json:"first_name" binding:"required"`
	LastName        string     `json:"last_name" binding:"required"`
	Email           string     `json:"email" binding:"required,email"`
	Passwd          string     `json:"-" binding:"required"`
	HouseNumber     string     `json:"house_number"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u *User) RegisterWithPassword(ctx context.Context, plainPassword string) error {
	if strings.TrimSpace(plainPassword) == "" {
		return errors.New("Password is required!")
	}

	hashedPasswd, err := utils.HashPassword(plainPassword)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO users (
			first_name, last_name, email, passwd, house_number, email_verified_at, is_active
		)
		VALUES ($1, $2, LOWER(TRIM($3)), $4, $5, NULL, FALSE)
		RETURNING id, email, house_number, email_verified_at, is_active, created_at, updated_at
	`

	var verifiedAt sql.NullTime
	err = db.DB.QueryRowContext(
		ctx,
		query,
		u.FirstName,
		u.LastName,
		u.Email,
		hashedPasswd,
		u.HouseNumber,
	).Scan(
		&u.ID,
		&u.Email,
		&u.HouseNumber,
		&verifiedAt,
		&u.IsActive,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		return err
	}

	if verifiedAt.Valid {
		u.EmailVerifiedAt = &verifiedAt.Time
	}
	u.Passwd = ""
	return nil
}

func ActivateUserByID(ctx context.Context, userID int64) error {
	query := `
		UPDATE users
		SET is_active = TRUE,
		    email_verified_at = COALESCE(email_verified_at, NOW()),
		    updated_at = NOW()
		WHERE id = $1
	`
	res, err := db.DB.ExecContext(ctx, query, userID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (u *User) Authenticate(ctx context.Context) error {
	query := "SELECT id, passwd FROM users WHERE email = $1 AND is_active = $2"
	var retrievedHashedPassword string
	if err := db.DB.QueryRowContext(ctx, query, u.Email, "true").Scan(&u.ID, &retrievedHashedPassword); err != nil {
		return err
	}
	if !utils.CompareHashedPassword(retrievedHashedPassword, u.Passwd) {
		return errors.New("Invalid credentials")
	}

	return nil
}

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrWrongPassword = errors.New("wrong password")
)

type Profile struct {
	ID          int64     `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Email       string    `json:"email"`
	HouseNumber string    `json:"house_number"`
	CreatedAt   time.Time `json:"created_at"`
	HasAvatar   bool      `json:"has_avatar"`
}

func GetProfile(ctx context.Context, userID int64) (*Profile, error) {
	const query = `
		SELECT u.id, u.first_name, u.last_name, u.email, u.house_number, u.created_at,
		       EXISTS (SELECT 1 FROM user_avatars a WHERE a.user_id = u.id)
		FROM users u
		WHERE u.id = $1 AND u.is_active = TRUE
	`
	var p Profile
	err := db.DB.QueryRowContext(ctx, query, userID).Scan(
		&p.ID, &p.FirstName, &p.LastName, &p.Email, &p.HouseNumber, &p.CreatedAt, &p.HasAvatar,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	var currentHash string
	err := db.DB.QueryRowContext(
		ctx, `SELECT passwd FROM users WHERE id = $1 AND is_active = TRUE`, userID,
	).Scan(&currentHash)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}

	if !utils.CompareHashedPassword(currentHash, currentPassword) {
		return ErrWrongPassword
	}

	newHash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	_, err = db.DB.ExecContext(
		ctx, `UPDATE users SET passwd = $1, updated_at = NOW() WHERE id = $2`, newHash, userID,
	)
	return err
}
