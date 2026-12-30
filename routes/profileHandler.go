package routes

import (
	"context"
	"errors"
	"houshold/models"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const maxAvatarBytes = 2 << 20 // 2 MiB

var allowedAvatarTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
}

func GetMe(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	profile, err := models.GetProfile(ctx, c.GetInt64("userId"))
	if errors.Is(err, models.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "A felhasználó nem található."})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Nem sikerült betölteni a profilt."})
		return
	}
	c.JSON(http.StatusOK, profile)
}

func UploadAvatar(c *gin.Context) {
	// Allow a little overhead for the multipart envelope on top of the file itself.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarBytes+(64<<10))

	header, err := c.FormFile("avatar")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "A kép legfeljebb 2 MB lehet."})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"message": "Hiányzik a feltöltött kép (avatar)."})
		return
	}

	file, err := header.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "A fájl nem olvasható."})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxAvatarBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "A fájl nem olvasható."})
		return
	}
	if len(data) > maxAvatarBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "A kép legfeljebb 2 MB lehet."})
		return
	}

	// Detect the type from the content; the client-supplied type is not trusted.
	contentType := http.DetectContentType(data)
	if !allowedAvatarTypes[contentType] {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"message": "Csak JPEG, PNG vagy WebP kép tölthető fel."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := models.SaveAvatar(ctx, c.GetInt64("userId"), contentType, data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Nem sikerült menteni a képet."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "A profilkép frissítve."})
}

func GetAvatar(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	contentType, data, err := models.GetAvatar(ctx, c.GetInt64("userId"))
	if errors.Is(err, models.ErrAvatarNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "Nincs profilkép."})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Nem sikerült betölteni a képet."})
		return
	}

	c.Header("Cache-Control", "private, no-cache")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, contentType, data)
}

func DeleteAvatar(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := models.DeleteAvatar(ctx, c.GetInt64("userId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Nem sikerült törölni a képet."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "A profilkép törölve."})
}

func ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Az új jelszó 8 és 72 karakter közötti legyen."})
		return
	}
	if req.CurrentPassword == req.NewPassword {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Az új jelszó nem egyezhet meg a jelenlegivel."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	err := models.ChangePassword(ctx, c.GetInt64("userId"), req.CurrentPassword, req.NewPassword)
	switch {
	case errors.Is(err, models.ErrWrongPassword):
		c.JSON(http.StatusForbidden, gin.H{"message": "A jelenlegi jelszó hibás."})
	case errors.Is(err, models.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "A felhasználó nem található."})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Nem sikerült megváltoztatni a jelszót."})
	default:
		c.JSON(http.StatusOK, gin.H{"message": "A jelszó megváltozott."})
	}
}
