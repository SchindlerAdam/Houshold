package models

import (
	"context"
	"fmt"
	"houshold/db"
	"time"
)

type PickupReminderRow struct {
	UserID    int64
	TrashID   int64
	FirstName string
	LastName  string
	Email     string
	LabelHU   string
}

type RecipientReminder struct {
	UserID      int64
	FirstName   string
	LastName    string
	Email       string
	TrashIDs    []int64
	TrashLabels []string
}

func GetPendingPickupReminders(ctx context.Context, targetDate time.Time) ([]RecipientReminder, error) {
	const query = `
		SELECT
			u.id,
			t.id,
			u.first_name,
			u.last_name,
			u.email,
			t.label_hu
		FROM pickup_schedules ps
		INNER JOIN user_trash_subscription uts ON uts.trash_id = ps.trash_id
		INNER JOIN users u ON u.id = uts.user_id
		INNER JOIN trash t	ON t.id = ps.trash_id
		LEFT JOIN notification_logs nl	ON nl.user_id = u.id AND nl.pickup_date = ps.pickup_date  AND nl.trash_id = ps.trash_id
		WHERE ps.pickup_date = $1 AND u.is_active = TRUE  AND u.email_verified_at IS NOT NULL  AND nl.id IS NULL
		ORDER BY u.id, t.id
	`

	dateStr := targetDate.Format(time.DateOnly)
	rows, err := db.DB.QueryContext(ctx, query, dateStr)
	if err != nil {
		return nil, fmt.Errorf("Query pending reminders for %s: %w", dateStr, err)
	}
	defer rows.Close()

	grouped := make(map[int64]*RecipientReminder)
	order := make([]int64, 0)

	for rows.Next() {
		var r PickupReminderRow
		if err := rows.Scan(&r.UserID, &r.TrashID, &r.FirstName, &r.LastName, &r.Email, &r.LabelHU); err != nil {
			return nil, fmt.Errorf("Qcan reminder row: %w", err)
		}

		entry, exists := grouped[r.UserID]
		if !exists {
			entry = &RecipientReminder{
				UserID:    r.UserID,
				FirstName: r.FirstName,
				LastName:  r.LastName,
				Email:     r.Email,
			}
			grouped[r.UserID] = entry
			order = append(order, r.UserID)
		}
		entry.TrashIDs = append(entry.TrashIDs, r.TrashID)
		entry.TrashLabels = append(entry.TrashLabels, r.LabelHU)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Iterate reminder rows: %w", err)
	}

	result := make([]RecipientReminder, 0, len(order))
	for _, userID := range order {
		result = append(result, *grouped[userID])
	}
	return result, nil
}

func MarkNotificationSent(ctx context.Context, userID, trashID int64, pickupDate time.Time) error {
	const query = `
		INSERT INTO notification_logs (user_id, pickup_date, trash_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, pickup_date, trash_id) DO NOTHING
	`
	_, err := db.DB.ExecContext(ctx, query, userID, pickupDate.Format(time.DateOnly), trashID)
	if err != nil {
		return fmt.Errorf("Insert notification log (user=%d, trash=%d): %w", userID, trashID, err)
	}
	return nil
}
