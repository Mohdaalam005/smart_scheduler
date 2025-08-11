package handler

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "smart-scheduler/internal/service"
)

type ScheduleHandler struct {
    scheduler service.SchedulerService
}

func NewScheduleHandler(svc service.SchedulerService) *ScheduleHandler {
    return &ScheduleHandler{scheduler: svc}
}

type scheduleRequest struct {
    Participants []string `json:"participants"`
    Start        string   `json:"start"`   // ISO8601
    End          string   `json:"end"`     // ISO8601
    DurationMin  int      `json:"duration_min"`
    Title        string   `json:"title"`
}

func (h *ScheduleHandler) Schedule(c *gin.Context) {
    var req scheduleRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
        return
    }
    if len(req.Participants) == 0 || req.DurationMin <= 0 || req.Start == "" || req.End == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "participants, start, end, duration_min required"})
        return
    }
    start, err := time.Parse(time.RFC3339, req.Start)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start time"})
        return
    }
    end, err := time.Parse(time.RFC3339, req.End)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end time"})
        return
    }
    if !end.After(start) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid time range"})
        return
    }
    var ids []uuid.UUID
    for _, s := range req.Participants {
        id, err := uuid.Parse(s)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid participant id: " + s})
            return
        }
        ids = append(ids, id)
    }

    slot, err := h.scheduler.ScheduleMeeting(ids, start.UTC(), end.UTC(), time.Duration(req.DurationMin)*time.Minute, req.Title)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, slot)
}


