package handlers

import (
	"Practice/internal/database"
	"Practice/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetAccessPoints - получить все точки доступа
func GetAccessPoints(c *gin.Context) {
	var accessPoints []models.AccessPoint
	result := database.DB.Preload("Door").Find(&accessPoints)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, accessPoints)
}

// GetAccessPoint - получить точку доступа по ID
func GetAccessPoint(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var accessPoint models.AccessPoint
	result := database.DB.Preload("Door").First(&accessPoint, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Точка доступа не найдена"})
		return
	}
	c.JSON(http.StatusOK, accessPoint)
}

// CreateAccessPoint - создать точку доступа
func CreateAccessPoint(c *gin.Context) {
	var accessPoint models.AccessPoint
	if err := c.ShouldBindJSON(&accessPoint); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Create(&accessPoint)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	database.DB.Preload("Door").First(&accessPoint, accessPoint.ID)
	c.JSON(http.StatusCreated, accessPoint)
}

// UpdateAccessPoint - обновить точку доступа
func UpdateAccessPoint(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var accessPoint models.AccessPoint
	if result := database.DB.First(&accessPoint, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Точка доступа не найдена"})
		return
	}

	if err := c.ShouldBindJSON(&accessPoint); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&accessPoint)
	database.DB.Preload("Door").First(&accessPoint, accessPoint.ID)
	c.JSON(http.StatusOK, accessPoint)
}

// DeleteAccessPoint - удалить точку доступа
func DeleteAccessPoint(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	result := database.DB.Delete(&models.AccessPoint{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Точка доступа не найдена"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
