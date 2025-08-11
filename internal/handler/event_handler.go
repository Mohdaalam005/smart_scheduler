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

// GET /users/:userId/calendar
func (h *EventHandler) GetUserCalendar(c *gin.Context) {
    userIDStr := c.Param("userId")
    startStr := c.Query("start")
    endStr := c.Query("end")
    
    if startStr == "" || endStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "start and end query parameters are required"})
        return
    }
    
    uid, err := uuid.Parse(userIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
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
    
    // Transform to the expected response format
    var calendarEvents []map[string]string
    for _, event := range events {
        calendarEvents = append(calendarEvents, map[string]string{
            "title":     event.Title,
            "startTime": event.StartTime.Format(time.RFC3339),
            "endTime":   event.EndTime.Format(time.RFC3339),
        })
    }
    
    c.JSON(http.StatusOK, calendarEvents)
}


