package routes

import (
    "github.com/gin-gonic/gin"
    "smart-scheduler/internal/handler"
)

func RegisterRoutes(r *gin.Engine, userHandler *handler.UserHandler, eventHandler *handler.EventHandler, scheduleHandler *handler.ScheduleHandler) {
    r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

    r.GET("/users", userHandler.ListUsers)
    r.GET("/events", eventHandler.ListEvents)
    r.POST("/schedule", scheduleHandler.Schedule)
}


