package routes

import (
	"Practice/internal/config"
	"Practice/internal/handlers"
	"Practice/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Health check (публичный)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Аутентификация (будет позже)
	// r.POST("/api/v1/auth/login", handlers.Login)
	// r.POST("/api/v1/auth/register", handlers.Register)

	// Группа API v1 с аутентификацией
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware(cfg))
	{
		// Контроллеры (только ADMIN)
		controllersGroup := api.Group("/controllers")
		controllersGroup.Use(middleware.AdminMiddleware())
		{
			controllersGroup.GET("/", handlers.GetControllers)
			controllersGroup.GET("/:id", handlers.GetController)
			controllersGroup.POST("/", handlers.CreateController)
			controllersGroup.PUT("/:id", handlers.UpdateController)
			controllersGroup.DELETE("/:id", handlers.DeleteController)
		}

		// Двери (только ADMIN)
		doorsGroup := api.Group("/doors")
		doorsGroup.Use(middleware.AdminMiddleware())
		{
			doorsGroup.GET("/", handlers.GetDoors)
			doorsGroup.GET("/:id", handlers.GetDoor)
			doorsGroup.POST("/", handlers.CreateDoor)
			doorsGroup.PUT("/:id", handlers.UpdateDoor)
			doorsGroup.DELETE("/:id", handlers.DeleteDoor)
		}

		// Зоны (только ADMIN)
		zonesGroup := api.Group("/zones")
		zonesGroup.Use(middleware.AdminMiddleware())
		{
			zonesGroup.GET("/", handlers.GetZones)
			zonesGroup.GET("/:id", handlers.GetZone)
			zonesGroup.POST("/", handlers.CreateZone)
			zonesGroup.PUT("/:id", handlers.UpdateZone)
			zonesGroup.DELETE("/:id", handlers.DeleteZone)
		}

		// Точки доступа (только ADMIN)
		apGroup := api.Group("/access-points")
		apGroup.Use(middleware.AdminMiddleware())
		{
			apGroup.GET("/", handlers.GetAccessPoints)
			apGroup.GET("/:id", handlers.GetAccessPoint)
			apGroup.POST("/", handlers.CreateAccessPoint)
			apGroup.PUT("/:id", handlers.UpdateAccessPoint)
			apGroup.DELETE("/:id", handlers.DeleteAccessPoint)
		}

		// Карты доступа (только ADMIN)
		cardsGroup := api.Group("/access-cards")
		cardsGroup.Use(middleware.AdminMiddleware())
		{
			cardsGroup.GET("/", handlers.GetAccessCards)
			cardsGroup.GET("/:id", handlers.GetAccessCard)
			cardsGroup.POST("/", handlers.CreateAccessCard)
			cardsGroup.PUT("/:id", handlers.UpdateAccessCard)
			cardsGroup.DELETE("/:id", handlers.DeleteAccessCard)
		}

		// Шкафы (lockers) (только ADMIN)
		lockersGroup := api.Group("/lockers")
		lockersGroup.Use(middleware.AdminMiddleware())
		{
			lockersGroup.GET("/", handlers.GetLockers)
			lockersGroup.GET("/:id", handlers.GetLocker)
			lockersGroup.POST("/", handlers.CreateLocker)
			lockersGroup.PUT("/:id", handlers.UpdateLocker)
			lockersGroup.DELETE("/:id", handlers.DeleteLocker)
		}
	}

	return r
}
