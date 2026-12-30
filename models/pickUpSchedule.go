package models

import (
	"context"
	"database/sql"
	"fmt"
	"houshold/db"
	"strings"
	"time"
)

type PickupSchedule struct {
	PickupDate time.Time
	TrashID    int64
	SyncedAt   time.Time
}

type PickupSchedules []PickupSchedule

func (schedules PickupSchedules) Upsert(ctx context.Context) error {
	if len(schedules) == 0 {
		return nil
	}

	syncedAt := time.Now().UTC()

	placeholders := make([]string, 0, len(schedules))
	args := make([]any, 0, len(schedules)*3)

	for scheduleIndex, schedule := range schedules {
		paramOffset := scheduleIndex * 3
		placeholders = append(
			placeholders,
			fmt.Sprintf("($%d, $%d, $%d)", paramOffset+1, paramOffset+2, paramOffset+3),
		)
		args = append(args, schedule.PickupDate, schedule.TrashID, syncedAt)
	}

	query := fmt.Sprintf(`
		INSERT INTO pickup_schedules (pickup_date, trash_id, synced_at)
		VALUES %s
		ON CONFLICT (pickup_date, trash_id)
		DO UPDATE SET synced_at = EXCLUDED.synced_at
	`, strings.Join(placeholders, ", "))

	_, err := db.DB.ExecContext(ctx, query, args...)
	return err
}

func CheckTrashSchedule(ctx context.Context, targetDate time.Time) (PickupSchedules, error) {
	const query = `
		SELECT pickup_date, trash_id, synced_at
		FROM pickup_schedules
		WHERE pickup_date = $1
		ORDER BY trash_id
	`

	dateStr := targetDate.Format(time.DateOnly)
	rows, err := db.DB.QueryContext(ctx, query, dateStr)
	if err != nil {
		return nil, fmt.Errorf("Query pickup schedules for %s: %w", dateStr, err)
	}
	defer rows.Close()

	schedules := make(PickupSchedules, 0)
	for rows.Next() {
		var schedule PickupSchedule
		var syncedAt sql.NullTime

		if err := rows.Scan(&schedule.PickupDate, &schedule.TrashID, &syncedAt); err != nil {
			return nil, fmt.Errorf("Scan pickup schedule: %w", err)
		}
		if syncedAt.Valid {
			schedule.SyncedAt = syncedAt.Time
		}

		schedules = append(schedules, schedule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Iterate pickup schedules: %w", err)
	}

	return schedules, nil
}

func DeletePastPickupSchedules(ctx context.Context, cutoffDate time.Time) (int64, error) {
	const query = `
		DELETE FROM pickup_schedules
		WHERE pickup_date < $1
	`

	dateStr := cutoffDate.Format(time.DateOnly)
	res, err := db.DB.ExecContext(ctx, query, dateStr)
	if err != nil {
		return 0, fmt.Errorf("delete past pickup schedules before %s: %w", dateStr, err)
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rows affected for past pickup schedules delete: %w", err)
	}

	return deleted, nil
}
