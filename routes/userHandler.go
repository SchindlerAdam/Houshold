package routes

import (
	"context"
	"errors"
	"houshold/models"
	"houshold/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type registerRequest struct {
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	HouseNumber string `json:"house_number" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	user := models.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		HouseNumber: req.HouseNumber,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := user.RegisterWithPassword(ctx, req.Password); err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" { // unique_violation
			c.JSON(http.StatusConflict, gin.H{"message": "Email already registered."})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"message": "Registration failed."})
		return
	}

	rawToken, tokenHash, err := utils.GenerateVerificationToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to generate verification token."})
		return
	}

	verificationToken := models.EmailVerificationToken{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
	}

	if err := verificationToken.Save(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to save verification token."})
		return
	}

	mailer := utils.NewMailerFromEnv()
	if err := mailer.SendVerificationEmail(user.Email, user.FirstName, user.LastName, rawToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to send verification email."})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Registration successful. Please verify your email.",
		"user_id": user.ID,
	})
}

func Login(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var loginRequest loginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	user := models.User{
		Email:  loginRequest.Email,
		Passwd: loginRequest.Password,
	}
	if err := user.Authenticate(ctx); err != nil {
		c.JSON(http.StatusUnauthorized, err.Error())
		return
	}

	token, err := utils.GenerateJwt(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Login successful!", "token": token})
}
