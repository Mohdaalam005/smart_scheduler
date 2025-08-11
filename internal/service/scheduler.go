package service

import (
    "fmt"
    "sort"
    "time"

    "github.com/google/uuid"

    "smart-scheduler/internal/models"
    "smart-scheduler/internal/repository"
)

// Time related helpers, overridable for tests
var nowFunc = time.Now

func NowUTC() time.Time { return nowFunc().UTC() }

// TruncateToDayUTC returns the day start in UTC for the given time.
func TruncateToDayUTC(t time.Time) time.Time { return t.UTC().Truncate(24 * time.Hour) }

// TimeOfDayUTC returns duration since midnight UTC for hour/minute
func TimeOfDayUTC(hour, minute int) time.Duration { return time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute }

type SchedulerService interface {
    ScheduleMeeting(participantIDs []uuid.UUID, rangeStart, rangeEnd time.Time, duration time.Duration, title string) (Slot, error)
}

type schedulerService struct {
    users  repository.UserRepository
    events repository.EventRepository
}

func NewSchedulerService(users repository.UserRepository, events repository.EventRepository) SchedulerService {
    return &schedulerService{users: users, events: events}
}

// Slot represents a candidate slot
type Slot struct {
    Start time.Time `json:"start"`
    End   time.Time `json:"end"`
    Score int       `json:"score"`
}

// ScheduleMeeting implements the algorithm:
// - validate
// - fetch busy windows
// - compute per-user free windows
// - intersect
// - split into duration-length slots
// - score and pick best
// - create events transactionally
func (s *schedulerService) ScheduleMeeting(participantIDs []uuid.UUID, rangeStart, rangeEnd time.Time, duration time.Duration, title string) (Slot, error) {
    if len(participantIDs) == 0 {
        return Slot{}, fmt.Errorf("no participants provided")
    }
    if !rangeEnd.After(rangeStart) {
        return Slot{}, fmt.Errorf("invalid time range")
    }
    if duration <= 0 || duration > rangeEnd.Sub(rangeStart) {
        return Slot{}, fmt.Errorf("invalid duration")
    }

    // Validate participants exist
    idStrs := make([]string, 0, len(participantIDs))
    for _, id := range participantIDs {
        idStrs = append(idStrs, id.String())
    }
    users, err := s.users.GetByIDs(idStrs)
    if err != nil {
        return Slot{}, fmt.Errorf("validate participants: %w", err)
    }
    if len(users) != len(participantIDs) {
        return Slot{}, fmt.Errorf("one or more participants not found")
    }

    // Fetch busy times for all participants
    busyByUser := make(map[uuid.UUID][]models.Event)
    for _, uid := range participantIDs {
        events, err := s.events.ListByUserInRange(uid, rangeStart, rangeEnd)
        if err != nil {
            return Slot{}, fmt.Errorf("fetch busy for user %s: %w", uid.String(), err)
        }
        busyByUser[uid] = normalizeBusy(events, rangeStart, rangeEnd)
    }

    // Compute free windows per user
    freeByUser := make(map[uuid.UUID][]TimeWindow)
    for _, uid := range participantIDs {
        freeByUser[uid] = computeFreeWindows(busyByUser[uid], rangeStart, rangeEnd)
    }

    // Find common free windows
    common := intersectAll(freeByUser, participantIDs)

    // Split into slots
    var candidates []Slot
    for _, w := range common {
        for st := w.Start; st.Add(duration).Before(w.End) || st.Add(duration).Equal(w.End); st = st.Add(duration) {
            slot := Slot{Start: st.UTC(), End: st.Add(duration).UTC()}
            slot.Score = scoreSlot(slot, busyByUser, rangeStart)
            candidates = append(candidates, slot)
        }
    }

    if len(candidates) == 0 {
        return Slot{}, fmt.Errorf("no available slot")
    }

    sort.Slice(candidates, func(i, j int) bool {
        if candidates[i].Score == candidates[j].Score {
            return candidates[i].Start.Before(candidates[j].Start)
        }
        return candidates[i].Score > candidates[j].Score
    })

    chosen := candidates[0]

    // Persist events for each participant
    var toCreate []models.Event
    for _, uid := range participantIDs {
        toCreate = append(toCreate, models.Event{
            ID:        uuid.New(),
            UserID:    uid,
            StartTime: chosen.Start,
            EndTime:   chosen.End,
            Title:     title,
        })
    }
    if err := s.events.CreateMany(toCreate); err != nil {
        return Slot{}, fmt.Errorf("create events: %w", err)
    }
    return chosen, nil
}

// TimeWindow utility
type TimeWindow struct {
    Start time.Time
    End   time.Time
}

func normalizeBusy(events []models.Event, rangeStart, rangeEnd time.Time) []models.Event {
    // Ensure bounds
    out := make([]models.Event, 0, len(events))
    for _, e := range events {
        st := e.StartTime
        en := e.EndTime
        if en.Before(rangeStart) || st.After(rangeEnd) {
            continue
        }
        if st.Before(rangeStart) {
            st = rangeStart
        }
        if en.After(rangeEnd) {
            en = rangeEnd
        }
        if !en.After(st) {
            continue
        }
        e.StartTime = st.UTC()
        e.EndTime = en.UTC()
        out = append(out, e)
    }
    // Merge overlaps
    sort.Slice(out, func(i, j int) bool { return out[i].StartTime.Before(out[j].StartTime) })
    merged := []models.Event{}
    for _, e := range out {
        n := len(merged)
        if n == 0 || e.StartTime.After(merged[n-1].EndTime) {
            merged = append(merged, e)
            continue
        }
        if e.EndTime.After(merged[n-1].EndTime) {
            merged[n-1].EndTime = e.EndTime
        }
    }
    return merged
}

func computeFreeWindows(busy []models.Event, rangeStart, rangeEnd time.Time) []TimeWindow {
    free := []TimeWindow{}
    cursor := rangeStart
    for _, e := range busy {
        if e.StartTime.After(cursor) {
            free = append(free, TimeWindow{Start: cursor, End: e.StartTime})
        }
        if e.EndTime.After(cursor) {
            cursor = e.EndTime
        }
    }
    if cursor.Before(rangeEnd) {
        free = append(free, TimeWindow{Start: cursor, End: rangeEnd})
    }
    return free
}

func intersectAll(freeByUser map[uuid.UUID][]TimeWindow, ordered []uuid.UUID) []TimeWindow {
    if len(ordered) == 0 {
        return nil
    }
    acc := freeByUser[ordered[0]]
    for i := 1; i < len(ordered); i++ {
        acc = intersectTwo(acc, freeByUser[ordered[i]])
        if len(acc) == 0 {
            break
        }
    }
    return acc
}

func intersectTwo(a, b []TimeWindow) []TimeWindow {
    var out []TimeWindow
    i, j := 0, 0
    for i < len(a) && j < len(b) {
        start := maxTime(a[i].Start, b[j].Start)
        end := minTime(a[i].End, b[j].End)
        if end.After(start) {
            out = append(out, TimeWindow{Start: start, End: end})
        }
        if a[i].End.Before(b[j].End) {
            i++
        } else {
            j++
        }
    }
    return out
}

func maxTime(a, b time.Time) time.Time {
    if a.After(b) {
        return a
    }
    return b
}

func minTime(a, b time.Time) time.Time {
    if a.Before(b) {
        return a
    }
    return b
}

// scoreSlot applies the scoring rules.
// - Earlier slots score higher (linear decay by minutes from range start)
// - >=15m buffer before/after adjacent meetings: +20; else -50
// - Within working hours (9–17): +10
func scoreSlot(slot Slot, busy map[uuid.UUID][]models.Event, rangeStart time.Time) int {
    score := 0

    // Earlier within the requested range is better
    minutesFromRangeStart := int(slot.Start.Sub(rangeStart).Minutes())
    if minutesFromRangeStart > 0 {
        score -= minutesFromRangeStart / 10 // every 10 minutes later -1
    }

    // Buffer check per participant
    hasAllBuffers := true
    for _, events := range busy {
        beforeOK, afterOK := bufferAround(slot, events, 15*time.Minute)
        if !(beforeOK && afterOK) {
            hasAllBuffers = false
            break
        }
    }
    if hasAllBuffers {
        score += 20
    } else {
        score -= 50
    }

    // Working hours 9-17 local to UTC (we assume UTC working hours)
    if inWorkingHours(slot.Start, slot.End) {
        score += 10
    }

    return score
}

func bufferAround(slot Slot, events []models.Event, buf time.Duration) (bool, bool) {
    beforeOK := true
    afterOK := true
    startMinus := slot.Start.Add(-buf)
    endPlus := slot.End.Add(buf)
    for _, e := range events {
        // Violation if an event ends in (start-buf, start] inclusive
        if e.EndTime.After(startMinus) && (e.EndTime.Equal(slot.Start) || e.EndTime.Before(slot.Start)) {
            beforeOK = false
        }
        // Violation if an event starts in [end, end+buf) inclusive of end
        if (e.StartTime.Equal(slot.End) || e.StartTime.After(slot.End)) && e.StartTime.Before(endPlus) {
            afterOK = false
        }
        if !(beforeOK && afterOK) {
            break
        }
    }
    return beforeOK, afterOK
}

func inWorkingHours(start, end time.Time) bool {
    sh, sm, _ := start.Clock()
    eh, em, _ := end.Clock()
    startMinutes := sh*60 + sm
    endMinutes := eh*60 + em
    return startMinutes >= 9*60 && endMinutes <= 17*60
}

func max(a, b int) int { if a > b { return a }; return b }


