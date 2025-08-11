package handler

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "smart-scheduler/internal/repository"
)

type EventHandler struct {
    events repository.EventRepository
}

func NewEventHandler(events repository.EventRepository) *EventHandler {
    return &EventHandler{events: events}
}

// GET /events?user_id=...&start=...&end=...
func (h *EventHandler) ListEvents(c *gin.Context) {
    userIDStr := c.Query("user_id")
    startStr := c.Query("start")
    endStr := c.Query("end")
    if userIDStr == "" || startStr == "" || endStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "user_id, start, end are required"})
        return
    }
    uid, err := uuid.Parse(userIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
        return
    }
    start, err := time.Parse(time.RFC3339, startStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start time"})
        return
    }
    end, err := time.Parse(time.RFC3339, endStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end time"})
        return
    }
    if !end.After(start) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid time range"})
        return
    }
    events, err := h.events.ListByUserInRange(uid, start.UTC(), end.UTC())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, events)
}


