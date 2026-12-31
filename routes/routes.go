package routes

import (
	"santrikoding/backend-api/controllers" //import controller
	"santrikoding/backend-api/middlewares" //import middleware

	"github.com/gin-contrib/cors" //import library cors
	"github.com/gin-gonic/gin"    //import library gin
)

func SetupRouter() *gin.Engine {

	//initialize gin
	router := gin.Default()

	//setup cors
	router.Use(cors.New(cors.Config{
		AllowOrigins:  []string{"*"},
		AllowMethods:  []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders: []string{"Content-Length"},
	}))

	// route register
	router.POST("/api/register", controllers.Register)

	//route login
	router.POST("/api/login", controllers.Login)

	//route user get
	router.GET("/api/users", middlewares.AuthMiddleware(), controllers.FindUsers)

	//route user create
	router.POST("/api/users", middlewares.AuthMiddleware(), controllers.CreateUser)

	//route user by id
	router.GET("/api/users/:id", middlewares.AuthMiddleware(), controllers.FindUserById)

	//route user update
	router.PUT("/api/users/:id", middlewares.AuthMiddleware(), controllers.UpdateUser)

	//route user delete
	router.DELETE("/api/users/:id", middlewares.AuthMiddleware(), controllers.DeleteUser)

	return router
}
