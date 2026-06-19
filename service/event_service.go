package service

import (
	"context"
	"log"
	"rest-api-example/models"
	"rest-api-example/repository"
)

type EventService struct {
	repo repository.EventRepository
}

func NewEventService(ur repository.EventRepository) *EventService {
	return &EventService{
		repo: ur,
	}
}

func (us *EventService) Remove(ctx context.Context, eventID int64) (error) {
	err := us.repo.Remove(ctx, eventID)
	if err != nil {
		log.Printf("Error getting event by ID (%v) events: %v\n", eventID, err.Error())
		return err
	}
	return nil
}


func (us *EventService) GetByID(ctx context.Context, eventID int64) (*models.Event, error) {
	event, err := us.repo.GetByID(ctx, eventID)
	if err != nil {
		log.Printf("Error getting event by ID (%v) events: %v\n", eventID, err.Error())
		return nil, err
	}
	return event, nil
}

func (us *EventService) Add(ctx context.Context, event *models.Event) (*models.Event, error) {
	// business logic
	log.Println("EventService. Event before adding: ", event)
	result, err := us.repo.Add(ctx, event)
	log.Printf("EventService. Event after adding: %v === result: %v\n", event, &result)
	if err != nil {
		log.Println("Error add event: ", err.Error())
		return event, err
	}
	return result, nil
}

func (us *EventService) GetAll(ctx context.Context) ([]*models.Event, error) {
	events, err := us.repo.GetAll(ctx)
	if err != nil {
		log.Println("Error getting all events: ", err.Error())
		return nil, err
	}
	return events, nil
}

func (us *EventService) Update(ctx context.Context, event *models.Event, eventID int64) (*models.Event, error) {
	// business logic
	event.ID = eventID
	log.Println("EventService. Event before updating: ", event)
	updated, err := us.repo.Update(ctx, event)
	log.Printf("EventService. Event after updating: %v === result: %v\n", event, &updated)
	if err != nil {
		log.Println("Error updating event: ", err.Error())
		return event, err
	}
	return updated, nil
}

