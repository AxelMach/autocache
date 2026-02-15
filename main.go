package main

import (
	"autocache-api/internal/cache"
	"autocache-api/internal/database"
	"autocache-api/internal/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()
	cacheManager := cache.NewCacheManager()

	r := gin.Default()
	routes.RegisterRoutes(r, cacheManager)

	log.Println("🚀 Adaptive Cache API running at http://localhost:8080")
	r.Run(":8080")
}
