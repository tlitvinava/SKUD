package handlers

import (
	"Practice/internal/database"
	"Practice/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetControllers(c *gin.Context) {
	var controllers []models.Controller
	result := database.DB.Find(&controllers)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, controllers)
}

func GetController(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var controller models.Controller
	result := database.DB.First(&controller, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Контроллер не найден"})
		return
	}
	c.JSON(http.StatusOK, controller)
}

func CreateController(c *gin.Context) {
	var controller models.Controller
	if err := c.ShouldBindJSON(&controller); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Create(&controller)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusCreated, controller)
}

func UpdateController(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var controller models.Controller
	if result := database.DB.First(&controller, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Контроллер не найден"})
		return
	}

	if err := c.ShouldBindJSON(&controller); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&controller)
	c.JSON(http.StatusOK, controller)
}

func DeleteController(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	result := database.DB.Delete(&models.Controller{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Контроллер не найден"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
