package api

import (
	"net/http"
	"api-gateway-skripsi/controllers" // Pastikan import module sesuai
	"github.com/gin-gonic/gin"
)

var app *gin.Engine

func init() {
	// Inisialisasi Gin hanya sekali saat cold-start
	app = gin.Default()

	// Memasukkan konfigurasi CORS seperti di main.go sebelumnya
	app.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := app.Group("/api/v1")
	{
		api.POST("/moderate", controllers.ModerateText)
	}
}

// Handler adalah fungsi yang akan dieksekusi oleh Vercel Serverless
func Handler(w http.ResponseWriter, r *http.Request) {
	app.ServeHTTP(w, r)
}