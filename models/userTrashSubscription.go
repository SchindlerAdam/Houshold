package models

import (
	"context"
	"houshold/db"
)

type UserTrashSubscription struct {
	FirstName string
	LastName   string
	Email     string
	LabelHU   string
}

func GetTrashesByUsers(ctx context.Context) ([]UserTrashSubscription, error) {
	query := `
		SELECT u.first_name, u.last_name, u.email, t.label_hu
		FROM users u
		INNER JOIN user_trash_subscription uts ON u.id = uts.user_id
		INNER JOIN trash t ON t.id = uts.trash_id;`

	rows, err := db.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	userTrashSubscriptions := make([]UserTrashSubscription, 0)

	for rows.Next() {
		var userTrashSubscription UserTrashSubscription
		err := rows.Scan(
			&userTrashSubscription.FirstName,
			&userTrashSubscription.LastName,
			&userTrashSubscription.Email,
			&userTrashSubscription.LabelHU,
		)
		if err != nil {
			return nil, err
		}
		userTrashSubscriptions = append(userTrashSubscriptions, userTrashSubscription)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return userTrashSubscriptions, nil
}
