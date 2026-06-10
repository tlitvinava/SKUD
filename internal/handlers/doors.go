package handlers

import (
	"Practice/internal/database"
	"Practice/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetDoors - получить все двери
func GetDoors(c *gin.Context) {
	var doors []models.Door
	result := database.DB.Preload("Controller").Preload("FromZone").Preload("ToZone").Find(&doors)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, doors)
}

// GetDoor - получить дверь по ID
func GetDoor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var door models.Door
	result := database.DB.Preload("Controller").Preload("FromZone").Preload("ToZone").First(&door, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Дверь не найдена"})
		return
	}
	c.JSON(http.StatusOK, door)
}

// CreateDoor - создать дверь
func CreateDoor(c *gin.Context) {
	var door models.Door
	if err := c.ShouldBindJSON(&door); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Create(&door)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	database.DB.Preload("Controller").Preload("FromZone").Preload("ToZone").First(&door, door.ID)
	c.JSON(http.StatusCreated, door)
}

// UpdateDoor - обновить дверь
func UpdateDoor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var door models.Door
	if result := database.DB.First(&door, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Дверь не найдена"})
		return
	}

	if err := c.ShouldBindJSON(&door); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&door)
	database.DB.Preload("Controller").Preload("FromZone").Preload("ToZone").First(&door, door.ID)
	c.JSON(http.StatusOK, door)
}

// DeleteDoor - удалить дверь
func DeleteDoor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	result := database.DB.Delete(&models.Door{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Дверь не найдена"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
