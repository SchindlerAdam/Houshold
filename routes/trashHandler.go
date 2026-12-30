package routes

import (
	"context"
	"houshold/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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
