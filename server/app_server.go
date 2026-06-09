package server

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"rest-api-example/db"
	"rest-api-example/models"
	"rest-api-example/repository"
	"rest-api-example/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AppServer struct {
}

var (
	userService  *service.UserService
	eventService *service.EventService
)

// Initializes an APP Server. The server will initialize and return
// the database and the Rest server.
func (app *AppServer) NewAppServer() (*sql.DB, *gin.Engine) {
	database := db.Init()
	createServices(database)
	router := gin.Default()
	addRoutes(router)
	CreateAPIServer(router)
	return database, router
}

func createServices(database *sql.DB) {
	userRepo := repository.NewSQLiteUserRepository(database)
	userService = service.NewUserService(userRepo)
	eventRepo := repository.NewSQLiteEventRepository(database)
	eventService = service.NewEventService(eventRepo)
}

func getIDParam(ctx *gin.Context) (*int64, error) {
	id := ctx.Param("id")
	eventID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || len(id) < 1 {
		msg := fmt.Sprintf("Invalid Param ID: %v", id)
		return nil, errors.New(msg)
	}
	return &eventID, nil
}

func getUser(ctx *gin.Context) {
	userID, err := getIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return		
	}
	user, err := userService.GetByID(ctx, *userID)
	if err != nil {
		msg := fmt.Sprintf("Invalid User data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	fmt.Println("Returned user: ", user)
	ctx.JSON(http.StatusOK, user)
}


func removeEvent(ctx *gin.Context) {
	id := ctx.Param("id")
	eventID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || len(id) < 1 {
		msg := fmt.Sprintf("Invalid event ID: %v", id)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return		
	}
	err = eventService.Remove(ctx, eventID)
	if err != nil {
		msg := fmt.Sprintf("Invalid Event data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	msg := fmt.Sprintf("Removed event: %d", eventID)
	ctx.JSON(http.StatusOK, gin.H{
			"message": msg,
	})
}


func removeUser(ctx *gin.Context) {
	id := ctx.Param("id")
	userID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || len(id) < 1 {
		msg := fmt.Sprintf("Invalid user ID: %v", id)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return		
	}
	err = userService.Remove(ctx, userID)
	if err != nil {
		msg := fmt.Sprintf("Invalid User data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	msg := fmt.Sprintf("Removed user: %d", userID)
	ctx.JSON(http.StatusOK, gin.H{
			"message": msg,
	})
}

func getEvent(ctx *gin.Context) {
	eventID, err := getIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return		
	}
	event, err := eventService.GetByID(ctx, *eventID)
	if err != nil {
		msg := fmt.Sprintf("Invalid Event data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	fmt.Println("Returned event: ", event)
	ctx.JSON(http.StatusOK, event)
}

func getUsers(ctx *gin.Context) {
	fmt.Println("Get Users. UserService: ", userService)
	users, err := userService.GetAll(ctx)
	fmt.Println("Returned users: ", users)
	if err != nil {
		msg := fmt.Sprintf("Invalid user data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	ctx.JSON(http.StatusOK, users)
}

func createUser(ctx *gin.Context) {
	var user *models.User
	err := ctx.ShouldBindJSON(&user)
	fmt.Println("User from request: ", user)
	if err != nil {
		msg := fmt.Sprintf("Invalid User data: %v", err.Error())
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": msg,
		})
		return
	}
	user, err = userService.Add(ctx, user)
	if err != nil {
		fmt.Println("Error creating user: ", err.Error())
		log.Fatal(err)
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "User created!",
		"user":    &user,
	})
}

func getEvents(ctx *gin.Context) {
	fmt.Println("Get Event. EventService: ", eventService)
	events, err := eventService.GetAll(ctx)
	fmt.Println("Returned events: ", events)
	if err != nil {
		msg := fmt.Sprintf("Invalid event data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	ctx.JSON(http.StatusOK, events)
}

func createEvent(ctx *gin.Context) {
	var event *models.Event
	err := ctx.ShouldBindJSON(&event)
	fmt.Println("Event from request: ", event)
	if err != nil {
		msg := fmt.Sprintf("Invalid Event data: %v", err.Error())
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": msg,
		})
		return
	}
	event, err = eventService.Add(ctx, event)
	if err != nil {
		msg := fmt.Sprintf("Invalid event data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Event created!",
		"event":   &event,
	})
}

func updateEvent(ctx *gin.Context) {
	eventID, err := getIDParam(ctx)
	if err != nil {
		msg := fmt.Sprintf("Invalid event ID: %v", eventID)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return		
	}

	var event *models.Event
	err = ctx.ShouldBindJSON(&event)
	fmt.Println("Event from request: ", event)
	if err != nil {
		msg := fmt.Sprintf("Invalid Event data: %v", err.Error())
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return
	}
	updatedEvent, err := eventService.Update(ctx, event, *eventID)
	if err != nil {
		msg := fmt.Sprintf("Invalid Event data: %v", err.Error())
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Event updated!",
		"event":   &updatedEvent,
	})	
}

func updateUser(ctx *gin.Context) {
	userID, err := getIDParam(ctx)
	if err != nil {
		msg := fmt.Sprintf("Invalid user ID: %v", userID)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return		
	}
	var user *models.User
	err = ctx.ShouldBindJSON(&user)
	fmt.Println("User from request: ", user)
	if err != nil {
		msg := fmt.Sprintf("Invalid User data: %v", err.Error())
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return
	}
	user.ID = *userID
	updatedUser, err := userService.Update(ctx, user, *userID)
	if err != nil {
		msg := fmt.Sprintf("Invalid User data: %v", err.Error())
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": msg,
		})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "User updated!",
		"user":   &updatedUser,
	})	
}
