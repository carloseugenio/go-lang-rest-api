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

func init() {
    // Adds file name and line number to standard log outputs
    log.SetFlags(log.LstdFlags | log.Lshortfile)	
}

// Initializes an APP Server. The server will initialize and return
// the database and the Rest server.
func (app *AppServer) NewAppServer() (*sql.DB, *gin.Engine) {
	
	// Create a text handler that includes source code position
	// opts := &slog.HandlerOptions{AddSource: true}
	// log = slog.New(slog.NewTextHandler(os.Stdout, opts))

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

func noRouteHandler(ctx *gin.Context) {
	log.Printf("404 Route Not Found for Path: %s | Method: %s\n", 
		ctx.Request.URL.Path, ctx.Request.Method)
	ctx.JSON(http.StatusNotFound, gin.H{"message": "route not found"})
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
	log.Println("Returned user: ", user)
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
	log.Println("Returned event: ", event)
	ctx.JSON(http.StatusOK, event)
}

func getUsers(ctx *gin.Context) {
	log.Println("Get Users. UserService: ", userService)
	users, err := userService.GetAll(ctx)
	log.Println("Returned users: ", users)
	if err != nil {
		msg := fmt.Sprintf("Invalid user data: %v", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": msg,
		})
		return
	}
	ctx.JSON(http.StatusOK, users)
}

func loginUser(ctx *gin.Context) {
	var user *models.User
	err := ctx.ShouldBindJSON(&user)
	log.Println("User from request: ", user)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid credentials",
		})
		return
	}
	token, err := userService.ValidateCredentials(ctx, user)
	log.Println("Token: ", token)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": "Invalid credentials",
		})
	} else {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Login successful!",
			"token":   token,
		})
	}
}

func createUser(ctx *gin.Context) {
	var user *models.User
	err := ctx.ShouldBindJSON(&user)
	log.Println("User from request: ", user)
	if err != nil {
		msg := fmt.Sprintf("Invalid User data: %v", err.Error())
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": msg,
		})
		return
	}
	user, err = userService.Add(ctx, user)
	if err != nil {
		log.Println("Error creating user: ", err.Error())
		log.Fatal(err)
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "User created!",
		"user":    &user,
	})
}

func getEvents(ctx *gin.Context) {
	log.Println("Get Event. EventService: ", eventService)
	events, err := eventService.GetAll(ctx)
	log.Println("Returned events: ", events)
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
	log.Println("Creating event...")
	var event *models.Event
	err := ctx.ShouldBindJSON(&event)
	log.Println("Event from request: ", event)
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
	log.Println("Event from request: ", event)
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
	log.Println("User from request: ", user)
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
		"user":    &updatedUser,
	})
}
