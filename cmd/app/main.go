package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "smart-scheduler/internal/config"
    "smart-scheduler/internal/database"
    "smart-scheduler/internal/handler"
    "smart-scheduler/internal/models"
    "smart-scheduler/internal/repository"
    "smart-scheduler/internal/routes"
    "smart-scheduler/internal/service"
)

func main() {
    // Load configuration (env vars)
    cfg := config.Load()
    
    // Debug: Print the configuration being used
    log.Printf("Database config - Host: %s, Port: %s, User: %s, DB: %s, SSL: %s", 
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBName, cfg.SSLMode)
    log.Printf("DSN: %s", cfg.DSN())

    // Initialize database and run migrations
    db, err := database.ConnectAndMigrate(cfg)
    if err != nil {
        log.Fatalf("failed to connect to database: %v", err)
    }

    // Wire repositories
    userRepo := repository.NewUserRepository(db)
    eventRepo := repository.NewEventRepository(db)

    // Wire services
    schedulerService := service.NewSchedulerService(userRepo, eventRepo)

    // Seed data if empty
    if err := seedIfEmpty(userRepo, eventRepo); err != nil {
        log.Printf("warning: seeding failed: %v", err)
    }

    // Setup HTTP server
    router := gin.Default()

    // Wire handlers
    userHandler := handler.NewUserHandler(userRepo)
    eventHandler := handler.NewEventHandler(eventRepo)
    scheduleHandler := handler.NewScheduleHandler(schedulerService)

    routes.RegisterRoutes(router, userHandler, eventHandler, scheduleHandler)

    port := cfg.AppPort
    if port == "" {
        port = "8080"
    }
    if envPort := os.Getenv("PORT"); envPort != "" { // Heroku/Render style
        port = envPort
    }

    if err := router.Run(":" + port); err != nil {
        log.Fatalf("server failed: %v", err)
    }
}

func seedIfEmpty(userRepo repository.UserRepository, eventRepo repository.EventRepository) error {
    count, err := userRepo.Count()
    if err != nil {
        return err
    }
    if count > 0 {
        return nil
    }

    users := []models.User{
        {ID: uuid.New(), Name: "Alice"},
        {ID: uuid.New(), Name: "Bob"},
        {ID: uuid.New(), Name: "Carol"},
    }
    if err := userRepo.CreateMany(users); err != nil {
        return err
    }

    // Create a few sample events (UTC, today/tomorrow windows)
    now := service.NowUTC()
    today := service.TruncateToDayUTC(now)
    tomorrow := today.AddDate(0, 0, 1)

    sample := []models.Event{
        {ID: uuid.New(), UserID: users[0].ID, Title: "Project Sync", StartTime: tomorrow.Add(service.TimeOfDayUTC(10, 0)), EndTime: tomorrow.Add(service.TimeOfDayUTC(11, 0))},
        {ID: uuid.New(), UserID: users[1].ID, Title: "1:1",          StartTime: tomorrow.Add(service.TimeOfDayUTC(11, 30)), EndTime: tomorrow.Add(service.TimeOfDayUTC(12, 0))},
        {ID: uuid.New(), UserID: users[2].ID, Title: "Deep Work",     StartTime: tomorrow.Add(service.TimeOfDayUTC(14, 0)), EndTime: tomorrow.Add(service.TimeOfDayUTC(15, 30))},
    }
    return eventRepo.CreateMany(sample)
}


