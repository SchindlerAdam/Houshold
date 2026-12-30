package models

import (
	"context"
	"database/sql"
	"errors"
	"houshold/db"
)

var ErrAvatarNotFound = errors.New("avatar not found")

func SaveAvatar(ctx context.Context, userID int64, contentType string, data []byte) error {
	const query = `
		INSERT INTO user_avatars (user_id, content_type, data, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id)
		DO UPDATE SET content_type = EXCLUDED.content_type, data = EXCLUDED.data, updated_at = NOW()
	`
	_, err := db.DB.ExecContext(ctx, query, userID, contentType, data)
	return err
}

func GetAvatar(ctx context.Context, userID int64) (contentType string, data []byte, err error) {
	const query = `SELECT content_type, data FROM user_avatars WHERE user_id = $1`
	err = db.DB.QueryRowContext(ctx, query, userID).Scan(&contentType, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrAvatarNotFound
	}
	return contentType, data, err
}

func DeleteAvatar(ctx context.Context, userID int64) error {
	_, err := db.DB.ExecContext(ctx, `DELETE FROM user_avatars WHERE user_id = $1`, userID)
	return err
}
