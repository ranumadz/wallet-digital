package main

import (
	"wallet-backend/config"
	"wallet-backend/controllers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db := config.ConnectDB()
	r := gin.Default()
	r.Use(cors.Default())

	r.POST("/register", func(c *gin.Context) {
		controllers.Register(c, db)
	})

	r.POST("/login", func(c *gin.Context) {
		controllers.Login(c, db)
	})

	r.POST("/topup", func(c *gin.Context) {
		controllers.TopUp(c, db)
	})

	r.Run(":8080")
}
