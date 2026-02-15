package routes

import (
	"autocache-api/internal/cache"
	"autocache-api/internal/database"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cacheManager *cache.CacheManager) {
	// GET semua produk
	r.GET("/api/products", func(c *gin.Context) {
		if cachedData, found := cacheManager.Get("all_products"); found {
			c.JSON(http.StatusOK, cachedData)
			return
		}

		products, err := database.GetAllProducts()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		cacheManager.Set("all_products", products, 1*time.Minute)
		c.JSON(http.StatusOK, products)
	})

	// POST produk baru
	r.POST("/api/products", func(c *gin.Context) {
		var p database.Product
		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := database.InsertProduct(p); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan produk"})
			return
		}

		cacheManager.Delete("all_products")
		c.JSON(http.StatusOK, gin.H{"status": "success"})
	})

	// PUT update produk
	r.PUT("/api/products/:id", func(c *gin.Context) {
		id := c.Param("id")
		var p database.Product
		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := database.UpdateProduct(id, p); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui produk"})
			return
		}

		cacheManager.Delete("all_products")
		c.JSON(http.StatusOK, gin.H{"status": "updated"})
	})

	// DELETE produk
	r.DELETE("/api/products/:id", func(c *gin.Context) {
		id := c.Param("id")

		if err := database.DeleteProduct(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus produk"})
			return
		}

		cacheManager.Clear()
		c.JSON(http.StatusOK, gin.H{"status": "deleted"})
	})

	// GET statistik cache
	r.GET("/api/cache/stats", func(c *gin.Context) {
		c.JSON(http.StatusOK, cacheManager.Stats())
	})

	log.Println("✅ Adaptive cache route registered")
}
