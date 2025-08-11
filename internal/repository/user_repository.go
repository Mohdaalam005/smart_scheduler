package repository

import (
    "fmt"

    "gorm.io/gorm"

    "smart-scheduler/internal/models"
)

type UserRepository interface {
    List() ([]models.User, error)
    Count() (int64, error)
    CreateMany(users []models.User) error
    GetByIDs(ids []string) ([]models.User, error)
}

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) List() ([]models.User, error) {
    var out []models.User
    if err := r.db.Find(&out).Error; err != nil {
        return nil, fmt.Errorf("list users: %w", err)
    }
    return out, nil
}

func (r *userRepository) Count() (int64, error) {
    var c int64
    if err := r.db.Model(&models.User{}).Count(&c).Error; err != nil {
        return 0, fmt.Errorf("count users: %w", err)
    }
    return c, nil
}

func (r *userRepository) CreateMany(users []models.User) error {
    if len(users) == 0 {
        return nil
    }
    if err := r.db.Create(&users).Error; err != nil {
        return fmt.Errorf("create users: %w", err)
    }
    return nil
}

func (r *userRepository) GetByIDs(ids []string) ([]models.User, error) {
    if len(ids) == 0 {
        return []models.User{}, nil
    }
    var users []models.User
    if err := r.db.Where("id IN ?", ids).Find(&users).Error; err != nil {
        return nil, fmt.Errorf("get users by ids: %w", err)
    }
    return users, nil
}


