package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/amareshwar3/apisentry/internal/services"
)

type APIKeyHandler struct {
	Service *services.APIKeyService
}

func NewAPIKeyHandler(service *services.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{Service: service}
}

func (h *APIKeyHandler) Create(c *gin.Context) {

	userIDStr := c.GetString("user_id")
	userID, _ := uuid.Parse(userIDStr)

	apiKey, err := h.Service.Create(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create api key"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":  apiKey.ID,
		"key": apiKey.Key,
	})
}

func (h *APIKeyHandler) List(c *gin.Context) {
	userIDStr := c.GetString("user_id")
	userID, _ := uuid.Parse(userIDStr)

	keys, err := h.Service.Repo.FindByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch keys"})
		return
	}

	c.JSON(http.StatusOK, keys)
}

func (h *APIKeyHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	err = h.Service.Repo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

type UpdateRateRequest struct {
	RateLimit int `json:"rate_limit"`
}

func (h *APIKeyHandler) UpdateRate(c *gin.Context) {

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req UpdateRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	role := c.GetString("role")

	err = h.Service.UpdateRateLimit(id, req.RateLimit, role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "rate limit updated"})
}
