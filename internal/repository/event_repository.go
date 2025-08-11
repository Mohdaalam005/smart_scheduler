package repository

import (
    "fmt"
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"

    "smart-scheduler/internal/models"
)

type EventRepository interface {
    ListByUserInRange(userID uuid.UUID, start, end time.Time) ([]models.Event, error)
    CreateMany(events []models.Event) error
}

type eventRepository struct {
    db *gorm.DB
}

func NewEventRepository(db *gorm.DB) EventRepository {
    return &eventRepository{db: db}
}

func (r *eventRepository) ListByUserInRange(userID uuid.UUID, start, end time.Time) ([]models.Event, error) {
    var events []models.Event
    if err := r.db.Where("user_id = ? AND end_time > ? AND start_time < ?", userID, start, end).Order("start_time asc").Find(&events).Error; err != nil {
        return nil, fmt.Errorf("list events by user range: %w", err)
    }
    return events, nil
}

func (r *eventRepository) CreateMany(events []models.Event) error {
    if len(events) == 0 {
        return nil
    }
    if err := r.db.Transaction(func(tx *gorm.DB) error {
        if err := tx.Create(&events).Error; err != nil {
            return fmt.Errorf("create events: %w", err)
        }
        return nil
    }); err != nil {
        return err
    }
    return nil
}


