package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"example/FirstApi/internal/helper"
)


func GetSamsUsers(c *gin.Context) {
	users, err := helper.QueryRows("SELECT * FROM auth_users")

	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error fetching users"})
		return
	}

		

	c.JSON(http.StatusOK, users)
}
