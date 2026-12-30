package main

import (
	"santrikoding/backend-api/config"   //import configuration
	"santrikoding/backend-api/database" //import database
	"santrikoding/backend-api/routes"   //import route
)

func main() {

	//load config .env
	config.LoadEnv()

	//inisialisasi database
	database.InitDB()

	//setup router
	r := routes.SetupRouter()

	//mulai server
	r.Run(":" + config.GetEnv("APP_PORT", "3000"))
}
