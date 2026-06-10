package handlers

import (
	"Practice/internal/database"
	"Practice/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetZones - получить все зоны
func GetZones(c *gin.Context) {
	var zones []models.Zone
	result := database.DB.Preload("Organization").Find(&zones)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, zones)
}

// GetZone - получить зону по ID
func GetZone(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var zone models.Zone
	result := database.DB.Preload("Organization").First(&zone, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Зона не найдена"})
		return
	}
	c.JSON(http.StatusOK, zone)
}

// CreateZone - создать зону
func CreateZone(c *gin.Context) {
	var zone models.Zone
	if err := c.ShouldBindJSON(&zone); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Create(&zone)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	database.DB.Preload("Organization").First(&zone, zone.ID)
	c.JSON(http.StatusCreated, zone)
}

// UpdateZone - обновить зону
func UpdateZone(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var zone models.Zone
	if result := database.DB.First(&zone, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Зона не найдена"})
		return
	}

	if err := c.ShouldBindJSON(&zone); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&zone)
	database.DB.Preload("Organization").First(&zone, zone.ID)
	c.JSON(http.StatusOK, zone)
}

// DeleteZone - удалить зону
func DeleteZone(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	result := database.DB.Delete(&models.Zone{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Зона не найдена"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
