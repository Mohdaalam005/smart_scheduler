package service

import (
    "testing"
    "time"

    "github.com/google/uuid"
    "smart-scheduler/internal/models"
)

func TestIntersectAndScoring(t *testing.T) {
    fixed := time.Date(2025, 1, 2, 8, 0, 0, 0, time.UTC)
    nowFunc = func() time.Time { return fixed }

    uid := uuid.New()
    busy := map[uuid.UUID][]models.Event{
        uid: {
            {StartTime: time.Date(2025, 1, 2, 9, 0, 0, 0, time.UTC), EndTime: time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC)},
            {StartTime: time.Date(2025, 1, 2, 12, 0, 0, 0, time.UTC), EndTime: time.Date(2025, 1, 2, 13, 0, 0, 0, time.UTC)},
        },
    }

    // Free windows in 8-17: [8-9], [10-12], [13-17]
    free := computeFreeWindows(busy[uid], time.Date(2025, 1, 2, 8, 0, 0, 0, time.UTC), time.Date(2025, 1, 2, 17, 0, 0, 0, time.UTC))
    if len(free) != 3 {
        t.Fatalf("expected 3 free windows, got %d", len(free))
    }

    // Score a slot 10:00-10:30 - should be in working hours; buffer before is true (ends at 10:00), after before 12 is long enough
    slot := Slot{Start: time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC), End: time.Date(2025, 1, 2, 10, 30, 0, 0, time.UTC)}
    s := scoreSlot(slot, busy, time.Date(2025, 1, 2, 8, 0, 0, 0, time.UTC))
    if s <= 0 {
        t.Fatalf("expected positive score, got %d", s)
    }
}


