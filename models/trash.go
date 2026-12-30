package models

import (
	"context"
	"fmt"
	"houshold/db"
	"strings"
)

type Trash struct {
	ID      int64
	Type    string
	LabelHU string
}

func GetAll(ctx context.Context) ([]Trash, error) {
	query := "SELECT * FROM trash"
	rows, err := db.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	trashSlice := make([]Trash, 0)
	for rows.Next() {
		var trash Trash
		if err := rows.Scan(&trash.ID, &trash.Type, &trash.LabelHU); err != nil {
			return nil, err
		}
		trashSlice = append(trashSlice, trash)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return trashSlice, nil
}

func SubscribeUserForTrash(ctx context.Context, userId int64, trashIds []int64) error {
	if len(trashIds) == 0 {
		return nil
	}

	uniqueTrashIds := make(map[int64]struct{}, len(trashIds))
	for _, trashId := range trashIds {
		uniqueTrashIds[trashId] = struct{}{}
	}

	placeholders := make([]string, 0, len(uniqueTrashIds))
	args := make([]any, 0, len(uniqueTrashIds)*2)

	paramIndex := 0
	for trashId := range uniqueTrashIds {
		placeholders = append(placeholders, fmt.Sprintf("($%d, $%d)", paramIndex+1, paramIndex+2))
		args = append(args, userId, trashId)
		paramIndex += 2
	}

	query := fmt.Sprintf(`
		INSERT INTO user_trash_subscription (user_id, trash_id)
		VALUES %s
		ON CONFLICT (user_id, trash_id) DO NOTHING
	`, strings.Join(placeholders, ", "))

	_, err := db.DB.ExecContext(ctx, query, args...)
	return err
}
