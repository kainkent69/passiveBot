package server

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Serve() {

	srvr := gin.Default()
	srvr.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"done": "true"})
	})

	srvr.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Use this to remove automatic redirection
	srvr.RedirectTrailingSlash = false

	// preflight
	srvr.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(204)
	})
	srvr.Run(":8000")
}
