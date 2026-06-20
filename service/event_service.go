package service

import (
	"context"
	"errors"
	"log"
	"rest-api-example/models"
	"rest-api-example/repository"

	"github.com/gin-gonic/gin"
)

type EventService struct {
	repo repository.EventRepository
}

func NewEventService(ur repository.EventRepository) *EventService {
	return &EventService{
		repo: ur,
	}
}

func (es *EventService) Remove(ctx context.Context, eventID int64) (error) {
	dbEvent, err := es.repo.GetByID(ctx, eventID)
	log.Println("DBEvent: ", dbEvent)
	if err != nil {
		log.Println("Could not fetch event: ", err)
		return err
	}
	ctxUserId := (ctx.(*gin.Context)).GetInt64("userId")
	if dbEvent.UserID != ctxUserId {
		log.Printf("dbEvent.UserID: [%v] is not the same as context.userId [%v]./n", dbEvent.UserID, ctxUserId)
		return errors.New("Not authorized to remove Event. UserID is not the same as the logged in user")
	}

	err = es.repo.Remove(ctx, eventID)
	if err != nil {
		log.Printf("Error getting event by ID (%v) events: %v\n", eventID, err.Error())
		return err
	}
	return nil
}


func (es *EventService) GetByID(ctx context.Context, eventID int64) (*models.Event, error) {
	event, err := es.repo.GetByID(ctx, eventID)
	if err != nil {
		log.Printf("Error getting event by ID (%v) events: %v\n", eventID, err.Error())
		return nil, err
	}
	return event, nil
}

func (es *EventService) Add(ctx context.Context, event *models.Event) (*models.Event, error) {
	// business logic
	ctxUserId := (ctx.(*gin.Context)).GetInt64("userId")
	event.UserID = ctxUserId
	log.Println("EventService. Event before adding: ", event)
	result, err := es.repo.Add(ctx, event)
	log.Printf("EventService. Event after adding: %v === result: %v\n", event, &result)
	if err != nil {
		log.Println("Error add event: ", err.Error())
		return event, err
	}
	return result, nil
}

func (es *EventService) GetAll(ctx context.Context) ([]*models.Event, error) {
	events, err := es.repo.GetAll(ctx)
	if err != nil {
		log.Println("Error getting all events: ", err.Error())
		return nil, err
	}
	return events, nil
}

func (es *EventService) Update(ctx context.Context, event *models.Event, eventID int64) (*models.Event, error) {
	// business logic
	log.Printf("Finding the event [%v] in the database to update event [%v].\n", eventID, event)
	dbEvent, err := es.repo.GetByID(ctx, eventID)
	log.Println("DBEvent: ", dbEvent)
	if err != nil {
		log.Println("Could not fetch event: ", err)
		return nil, err
	}
	ctxUserId := (ctx.(*gin.Context)).GetInt64("userId")
	if dbEvent.UserID != ctxUserId {
		log.Printf("dbEvent.UserID: [%v] is not the same as context.userId [%v]./n", dbEvent.UserID, ctxUserId)
		return nil, errors.New("Not authorized to update Event. UserID is not the same as the logged in user")
	}
	event.ID = eventID
	event.UserID = ctxUserId
	log.Println("EventService. Event before updating: ", event)
	updated, err := es.repo.Update(ctx, event)
	log.Printf("EventService. Event after updating: %v === result: %v\n", event, &updated)
	if err != nil {
		log.Println("Error updating event: ", err.Error())
		return event, err
	}
	return updated, nil
}

