package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "smart-scheduler/internal/repository"
)

type UserHandler struct {
    users repository.UserRepository
}

func NewUserHandler(users repository.UserRepository) *UserHandler {
    return &UserHandler{users: users}
}

func (h *UserHandler) ListUsers(c *gin.Context) {
    list, err := h.users.List()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, list)
}


