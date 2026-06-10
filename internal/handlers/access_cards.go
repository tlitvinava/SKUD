package handlers

import (
	"Practice/internal/database"
	"Practice/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetAccessCards - получить все карты доступа
func GetAccessCards(c *gin.Context) {
	var cards []models.AccessCard
	result := database.DB.Preload("Employee").Find(&cards)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, cards)
}

// GetAccessCard - получить карту по ID
func GetAccessCard(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var card models.AccessCard
	result := database.DB.Preload("Employee").First(&card, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Карта не найдена"})
		return
	}
	c.JSON(http.StatusOK, card)
}

// CreateAccessCard - создать карту доступа
func CreateAccessCard(c *gin.Context) {
	var card models.AccessCard
	if err := c.ShouldBindJSON(&card); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Create(&card)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	database.DB.Preload("Employee").First(&card, card.ID)
	c.JSON(http.StatusCreated, card)
}

// UpdateAccessCard - обновить карту доступа
func UpdateAccessCard(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var card models.AccessCard
	if result := database.DB.First(&card, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Карта не найдена"})
		return
	}

	if err := c.ShouldBindJSON(&card); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&card)
	database.DB.Preload("Employee").First(&card, card.ID)
	c.JSON(http.StatusOK, card)
}

// DeleteAccessCard - удалить карту доступа
func DeleteAccessCard(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	result := database.DB.Delete(&models.AccessCard{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Карта не найдена"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
