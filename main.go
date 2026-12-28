package main

import (
	"santrikoding/backend-api/config"

	"github.com/gin-gonic/gin" //Import library Gin
)

func main() {
	config.LoadEnv()  //konfigurasi .env

	router := gin.Default()   //Inisialisasi Gin
	router.GET("/", func(c *gin.Context) {    //membuat route dengan method GET
		c.JSON(200, gin.H{
			"message": "Hello World!!",
		})
	})
	router.Run(":" + config.GetEnv("APP_PORT", "3000")) //mulai server dengan port 3000
}