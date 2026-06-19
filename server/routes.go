package server

import "github.com/gin-gonic/gin"

// Creates the API routes for the requirements. See api-plan.md
func addRoutes(router *gin.Engine) {
	router.GET("/events", getEvents)
	router.GET("/events/:id", getEvent)
	router.DELETE("/events/:id", removeEvent)
	router.PUT("/events", updateEvent)
	router.POST("/events", createEvent)
	router.GET("/users", getUsers)
	router.PUT("/users/:id", updateUser)
	router.GET("/users/:id", getUser)
	router.DELETE("/users/:id", removeUser)
	router.POST("/signup", createUser)
	router.POST("/login", loginUser)
}
