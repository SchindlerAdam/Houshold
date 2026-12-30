package service

import (
	"context"
	"encoding/json"
	"fmt"
	"houshold/models"
	"houshold/utils"
	"log"
	"net/http"
	"time"
)

const (
	//url              = "https://gyhg.bluespot.hu/api/get_schedule_from_code?gyhg_account_place_code=622311"
	url              = "http://127.0.0.1:9000/api/get_schedule_from_code?gyhg_account_place_code=622311"
	syncIntervalGYHG = 7 * 24 * time.Hour
	reminderHour     = 12
	reminderMinute   = 53
	reminderZone     = "Europe/Budapest"
)

type PickupScheduleResponse struct {
	Data PickupScheduleData `json:"data"`
}

type PickupScheduleData struct {
	Bio      []string `json:"bio"`
	Mixed    []string `json:"mixed"`
	Leftover []string `json:"leftover"`
	Recycle  []string `json:"recycle"`
}

func StartTrashScheduleSync(ctx context.Context) {
	runSync := func() {
		upsertTrashInformation(ctx)
		log.Println("Trash schedule sync completed!")
	}
	runSync()

	ticker := time.NewTicker(syncIntervalGYHG)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("Trash schedule sync stopped")
			return
		case <-ticker.C:
			runSync()
		}
	}
}

func upsertTrashInformation(ctx context.Context) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Failed to build request: %v", err)
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to fetch schedule: %v", err)
		return
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("Unexpected status %d", response.StatusCode)
		return
	}

	var schedule PickupScheduleResponse
	if err := json.NewDecoder(response.Body).Decode(&schedule); err != nil {
		log.Printf("Failed to decode schedule json: %v", err)
		return
	}

	trashes, err := models.GetAll(reqCtx)
	if err != nil {
		log.Printf("Failed to load trashes: %v", err)
		return
	}

	schedules, err := mapSchedulesToTrash(schedule, trashes, time.Now().UTC())
	if err != nil {
		log.Printf("Failed to map schedules: %v", err)
		return
	}

	if err := schedules.Upsert(reqCtx); err != nil {
		log.Printf("Failed to upsert schedules: %v", err)
		return
	}

	loc, err := time.LoadLocation(reminderZone)
	if err != nil {
		log.Printf("Failed to load %s location for cleanup: %v", reminderZone, err)
		loc = time.UTC
	}
	today := time.Now().In(loc)

	deleted, err := models.DeletePastPickupSchedules(reqCtx, today)
	if err != nil {
		log.Printf("Failed to delete past pickup schedules: %v", err)
	} else if deleted > 0 {
		log.Printf("Deleted %d past pickup schedules before %s", deleted, today.Format(time.DateOnly))
	}

	log.Printf("Trash schedule sync completed: %d records", len(schedules))
}

func mapSchedulesToTrash(
	scheduleResp PickupScheduleResponse,
	trashes []models.Trash,
	syncedAt time.Time,
) (models.PickupSchedules, error) {
	trashIDByType := make(map[string]int64, len(trashes))
	for _, trash := range trashes {
		trashIDByType[trash.Type] = trash.ID
	}

	schedulesByType := map[string][]string{
		"bio":      scheduleResp.Data.Bio,
		"mixed":    scheduleResp.Data.Mixed,
		"leftover": scheduleResp.Data.Leftover,
		"recycle":  scheduleResp.Data.Recycle,
	}

	result := make(models.PickupSchedules, 0)

	for trashType, dates := range schedulesByType {
		trashID, ok := trashIDByType[trashType]
		if !ok || len(dates) == 0 {
			continue
		}

		for _, rawDate := range dates {
			pickupDate, err := time.Parse(time.DateOnly, rawDate)
			if err != nil {
				return nil, fmt.Errorf("Invalid %s date %q: %w", trashType, rawDate, err)
			}

			result = append(result, models.PickupSchedule{
				PickupDate: pickupDate,
				TrashID:    trashID,
				SyncedAt:   syncedAt,
			})
		}
	}

	return result, nil
}

func StartDailyTrashScheduleCheck(ctx context.Context, mailer *utils.Email) {
	loc, err := time.LoadLocation(reminderZone)
	if err != nil {
		log.Printf("Failed to load %s location: %v", reminderZone, err)
		return
	}

	for {
		now := time.Now().In(loc)
		nextRun := nextDailyRun(now, loc, reminderHour, reminderMinute)

		timer := time.NewTimer(time.Until(nextRun))
		select {
		case <-ctx.Done():
			timer.Stop()
			log.Println("Daily trash schedule check stopped")
			return
		case <-timer.C:
			targetDate := time.Now().In(loc).AddDate(0, 0, 1)
			runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			err := SendPickupRemindersForDate(runCtx, mailer, targetDate)
			cancel()

			if err != nil {
				log.Printf("SendPickupRemindersForDate failed for %s: %v", targetDate.Format(time.DateOnly), err)
			}
		}
	}
}

func SendPickupRemindersForDate(ctx context.Context, mailer *utils.Email, targetDate time.Time) error {
	recipients, err := models.GetPendingPickupReminders(ctx, targetDate)
	if err != nil {
		return err
	}

	if len(recipients) == 0 {
		log.Printf("No pending pickup reminders for %s", targetDate.Format(time.DateOnly))
		return nil
	}

	dateStr := targetDate.Format(time.DateOnly)
	for _, r := range recipients {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := mailer.SendPickupReminderEmail(r.Email, r.FirstName, r.LastName, dateStr, r.TrashLabels); err != nil {
			log.Printf("Failed to send reminder to %s: %v", r.Email, err)
			continue
		}

		for _, trashID := range r.TrashIDs {
			logCtx, logCancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := models.MarkNotificationSent(logCtx, r.UserID, trashID, targetDate); err != nil {
				log.Printf("Failed to log notification (user=%d, trash=%d): %v", r.UserID, trashID, err)
			}
			logCancel()
		}
	}

	log.Printf("Processed %d pickup reminder recipients for %s", len(recipients), dateStr)
	return nil
}

func nextDailyRun(now time.Time, loc *time.Location, hour, minute int) time.Time {
	candidate := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, loc)
	if !candidate.After(now) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate
}
