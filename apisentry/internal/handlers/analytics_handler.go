package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/amareshwar3/apisentry/internal/services"
)

type AnalyticsHandler struct {
	Service *services.AnalyticsService
}

func NewAnalyticsHandler(service *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{Service: service}
}

func (h *AnalyticsHandler) GetUserAnalytics(c *gin.Context) {

	userIDStr := c.GetString("user_id")
	userID, _ := uuid.Parse(userIDStr)

	data, err := h.Service.GetUserSummary(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "analytics error"})
		return
	}

	c.JSON(http.StatusOK, data)
}


func (h *AnalyticsHandler) GetGlobalAnalytics(c *gin.Context) {

	data, err := h.Service.GetGlobalSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "global analytics error"})
		return
	}

	c.JSON(http.StatusOK, data)
}
