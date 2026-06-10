package handlers

import (
	"Practice/internal/database"
	"Practice/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetLockers(c *gin.Context) {
	var lockers []models.Locker
	result := database.DB.Find(&lockers)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, lockers)
}

func GetLocker(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var locker models.Locker
	result := database.DB.First(&locker, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Шкаф не найден"})
		return
	}
	c.JSON(http.StatusOK, locker)
}

func CreateLocker(c *gin.Context) {
	var locker models.Locker
	if err := c.ShouldBindJSON(&locker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Create(&locker)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusCreated, locker)
}

func UpdateLocker(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var locker models.Locker
	if result := database.DB.First(&locker, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Шкаф не найден"})
		return
	}

	if err := c.ShouldBindJSON(&locker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&locker)
	c.JSON(http.StatusOK, locker)
}

func DeleteLocker(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	result := database.DB.Delete(&models.Locker{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Шкаф не найден"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
