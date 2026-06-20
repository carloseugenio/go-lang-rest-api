package server

import (
	"rest-api-example/service"

	"github.com/gin-gonic/gin"
)

// Creates the API routes for the requirements. See api-plan.md
func addRoutes(router *gin.Engine) {
	router.GET("/events", getEvents)
	router.GET("/events/:id", getEvent)
	router.PUT("/events", updateEvent)
	// protected route per line example
	// router.POST("/events", service.Authorize(), createEvent)
	router.GET("/users", getUsers)
	router.PUT("/users/:id", updateUser)
	router.GET("/users/:id", getUser)
	router.DELETE("/users/:id", removeUser)
	router.POST("/signup", createUser)
	router.POST("/login", loginUser)
	router.NoRoute(noRouteHandler)
	addProtectedRoutes(router)
}

func addProtectedRoutes(rounter *gin.Engine) {
// 	// Usually we should group the protected routes under a path
// 	// protected := rounter.Group("/auth")

// 	// Using an empty string we can have the proected 
// 	// routes under the root path
	proectedGroup := rounter.Group("")
	proectedGroup.Use(service.Authenticate())
	{
		proectedGroup.POST("/events", createEvent)
		proectedGroup.DELETE("/events/:id", removeEvent)
		proectedGroup.PUT("/events/:id", updateEvent)

	}
}
