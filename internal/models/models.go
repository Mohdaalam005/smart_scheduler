package models

import (
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

type User struct {
    ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
    Name      string         `gorm:"type:text;not null" json:"name"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Event struct {
    ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
    UserID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
    StartTime time.Time      `gorm:"type:timestamp with time zone;not null;index" json:"start_time"`
    EndTime   time.Time      `gorm:"type:timestamp with time zone;not null;index" json:"end_time"`
    Title     string         `gorm:"type:text;not null" json:"title"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
    
    // Relationship
    User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}


