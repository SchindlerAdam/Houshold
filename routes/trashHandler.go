package routes

import (
	"context"
	"errors"
	"houshold/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type trashSubscription struct {
	Ids []int64 `json:"ids" binding:"required"`
}

func GetAll(c *gin.Context) {
	trashes, err := models.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, trashes)

}

func SubscribeUserForTrash(c *gin.Context) {
	var trashSubscription trashSubscription
	if err := c.ShouldBindJSON(&trashSubscription); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	userId := c.GetInt64("userId")
	if err := models.SubscribeUserForTrash(ctx, userId, trashSubscription.Ids); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Trash subscription was successful!"})
}

func GetMySubscriptions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	trashes, err := models.GetUserSubscriptions(ctx, c.GetInt64("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Nem sikerült betölteni a feliratkozásokat."})
		return
	}
	c.JSON(http.StatusOK, trashes)
}

// ReplaceMySubscriptions sets the user's subscriptions to exactly the given ids.
// An empty list unsubscribes the user from everything.
func ReplaceMySubscriptions(c *gin.Context) {
	var req trashSubscription
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Hibás kérés: az ids lista kötelező."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err := models.ReplaceUserSubscriptions(ctx, c.GetInt64("userId"), req.Ids)
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23503" { // foreign_key_violation
		c.JSON(http.StatusBadRequest, gin.H{"message": "Ismeretlen kukatípus."})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Nem sikerült menteni a feliratkozást."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "A feliratkozás frissítve."})
}
