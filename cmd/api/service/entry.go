package handler

import (
	"diary_api/internal/helper"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllEntries(c *gin.Context) {
	user, err := helper.GetCurrentUser(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user.Entries})
}
