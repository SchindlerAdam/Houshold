package routes

import (
	"context"
	"houshold/models"
	"houshold/utils"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func VerifyEmail(c *gin.Context) {
	rawToken := strings.TrimSpace(c.Query("token"))
	if rawToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Hiányzik a megerősítő token."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	tokenHash := utils.HashVerificationToken(rawToken)
	if err := models.VerifyAndActivateUser(ctx, tokenHash); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "A fiókod sikeresen megerősítve."})
}
