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
    ParticipantIds   []string    `json:"participantIds"`
    DurationMinutes  int         `json:"durationMinutes"`
    TimeRange        timeRange   `json:"timeRange"`
}

type timeRange struct {
    Start string `json:"start"` // ISO8601
    End   string `json:"end"`   // ISO8601
}

type scheduleResponse struct {
    MeetingId       string   `json:"meetingId"`
    Title           string   `json:"title"`
    ParticipantIds  []string `json:"participantIds"`
    StartTime       string   `json:"startTime"`
    EndTime         string   `json:"endTime"`
}

func (h *ScheduleHandler) Schedule(c *gin.Context) {
    var req scheduleRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
        return
    }
    
    if len(req.ParticipantIds) == 0 || req.DurationMinutes <= 0 || req.TimeRange.Start == "" || req.TimeRange.End == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "participantIds, durationMinutes, and timeRange are required"})
        return
    }
    
    start, err := time.Parse(time.RFC3339, req.TimeRange.Start)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start time"})
        return
    }
    
    end, err := time.Parse(time.RFC3339, req.TimeRange.End)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end time"})
        return
    }
    
    if !end.After(start) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid time range"})
        return
    }
    
    var ids []uuid.UUID
    for _, s := range req.ParticipantIds {
        id, err := uuid.Parse(s)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid participant id: " + s})
            return
        }
        ids = append(ids, id)
    }

    slot, err := h.scheduler.ScheduleMeeting(ids, start.UTC(), end.UTC(), time.Duration(req.DurationMinutes)*time.Minute, "New Meeting")
    if err != nil {
        c.JSON(http.StatusConflict, gin.H{"error": "No available time slot found for all participants."})
        return
    }
    
    response := scheduleResponse{
        MeetingId:      "meeting-" + uuid.New().String()[:8],
        Title:          "New Meeting",
        ParticipantIds: req.ParticipantIds,
        StartTime:      slot.Start.Format(time.RFC3339),
        EndTime:        slot.End.Format(time.RFC3339),
    }
    
    c.JSON(http.StatusCreated, response)
}


