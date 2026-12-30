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
