package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"houshold/db"
	"time"
)

type EmailVerificationToken struct {
	ID        int64
	UserID    int64
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

var (
	ErrInvalidVerificationToken = errors.New("invalid verification token")
	ErrVerificationTokenUsed    = errors.New("verification token already used")
	ErrVerificationTokenExpired = errors.New("verification token expired")
)

func (evt *EmailVerificationToken) Save(ctx context.Context) error {
	query := `
		INSERT INTO email_verification_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	_, err := db.DB.ExecContext(ctx, query, evt.UserID, evt.TokenHash, evt.ExpiresAt)
	if err != nil {
		return fmt.Errorf("Save verification token: %w", err)
	}

	return nil
}

func VerifyAndActivateUser(ctx context.Context, tokenHash string) error {
	transaction, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("Begin verification tx: %w", err)
	}
	defer transaction.Rollback()

	var tokenID, userID int64
	var expiresAt time.Time
	var usedAt sql.NullTime

	err = transaction.QueryRowContext(
		ctx,
		`SELECT id, user_id, expires_at, used_at
		 FROM email_verification_tokens
		 WHERE token_hash = $1
		 FOR UPDATE`,
		tokenHash,
	).Scan(&tokenID, &userID, &expiresAt, &usedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidVerificationToken
	}
	if err != nil {
		return fmt.Errorf("Load verification token: %w", err)
	}

	if usedAt.Valid {
		return ErrVerificationTokenUsed

	}
	if time.Now().UTC().After(expiresAt) {
		return ErrVerificationTokenExpired
	}

	now := time.Now().UTC()

	if _, err := transaction.ExecContext(
		ctx,
		`UPDATE email_verification_tokens SET used_at = $1 WHERE id = $2`,
		now,
		tokenID,
	); err != nil {
		return fmt.Errorf("Mark token used: %w", err)
	}

	if _, err := transaction.ExecContext(
		ctx,
		`UPDATE users SET email_verified_at = $1, is_active = TRUE WHERE id = $2`,
		now,
		userID,
	); err != nil {
		return fmt.Errorf("activate user: %w", err)
	}

	return transaction.Commit()
}
