package repository

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"rest-api-example/models"
	"strconv"
)

const SELECT_ALL_EVENTS_QUERY = `SELECT ID, name, description, location, date_time FROM events;`
const INSERT_EVENT_QUERY = `INSERT INTO events  
	(name, description, location, date_time, user_id)
	VALUES (?, ?, ?, ?, ?);`
const SELECT_EVENT_BY_ID_QUERY = `SELECT ID, name, description, location, date_time FROM events
	WHERE ID = ?;
`
const DELTE_EVENT_QUERY = `DELETE FROM events WHERE ID = ?`
const UPDATE_EVENT_QUERY = `UPDATE events SET
	name = ?, description = ?, location = ?, date_time = ?
	WHERE ID = ?;`

type EventRepository interface {
	GetByID(ctx context.Context, eventID int64) (*models.Event, error)
	Add(ctx context.Context, event *models.Event) (*models.Event, error)
	Remove(ctx context.Context, eventID int64) error
	GetAll(ctx context.Context) ([]*models.Event, error)
	Update(ctx context.Context, event *models.Event) (*models.Event, error)
}

type SQLiteEventRepository struct {
	db *sql.DB
}

func NewSQLiteEventRepository(db *sql.DB) *SQLiteEventRepository {
	return &SQLiteEventRepository{
		db: db,
	}
}

func (sr *SQLiteEventRepository) Remove(ctx context.Context, eventID int64) (error) {
	if sr.db == nil {
		log.Println("EventRepository. Database instance can't be null")
		panic("Database instance is null on EventRepository")
	}
	stmt, err := sr.db.Prepare(DELTE_EVENT_QUERY)
	if err != nil {
		log.Printf("EventRepository Err: %v", err.Error())
		return err
	}
	defer stmt.Close()

	log.Println("EventRepository Delete values for event: ", eventID)
	result, err := stmt.Exec(eventID)
	log.Println("EventRepository Result after executing delete: ", result)
	if err != nil {
		log.Println("Error executing delete: ", err.Error())
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		log.Println("Error getting rows affected: ", err.Error())
		return err
	} else if rows == 0 {
		log.Println("No records deleted")
		return &RecordNotFoundError{
			entity: models.Event{},
			ID:     strconv.FormatInt(eventID, 10),
		}
	}
	return nil
}

func (sr *SQLiteEventRepository) GetByID(ctx context.Context, eventID int64) (*models.Event, error) {
	if sr.db == nil {
		log.Println("EventRepository. Database instance can't be null")
		panic("Database instance is null on EventRepository")
	}

	row := sr.db.QueryRow(SELECT_EVENT_BY_ID_QUERY, eventID)
	var e models.Event
	err := row.Scan(&e.ID, &e.Name, &e.Description, &e.Location, &e.DateTime)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Handle the specific case where no event was found
			log.Println("No event found with ID:", eventID)
			return nil, &RecordNotFoundError{
				entity: models.Event{},
				ID: strconv.FormatInt(eventID, 10),
			}
		} else {
			// Handle actual database or connection errors
			return nil, err
		}
	}
	return &e, nil
}

func (sr *SQLiteEventRepository) GetAll(ctx context.Context) ([]*models.Event, error) {
	if sr.db == nil {
		log.Println("EventRepository. Database instance can't be null")
		panic("Database instance is null on EventRepository")
	}

	rows, err := sr.db.Query(SELECT_ALL_EVENTS_QUERY)
	if err != nil {
		log.Println(err.Error())
		return []*models.Event{}, err
	}
	defer rows.Close()

	var events = []*models.Event{}
	for rows.Next() {
		e := models.Event{}
		err = rows.Scan(&e.ID, &e.Name, &e.Description, &e.Location, &e.DateTime)
		if err != nil {
			return nil, err
		}
		log.Println("ERepo. event row: ", e)
		events = append(events, &e)
	}
	log.Println("ERepo. Finished.")
	return events, nil
}

func (sr *SQLiteEventRepository) Add(ctx context.Context, event *models.Event) (*models.Event, error) {
	if sr.db == nil {
		log.Println("ERepo. Database instance can't be null")
		return nil, errors.New("Database instance is null on EventRepository")
	}
	log.Printf("ERepo. Add event. Executing: %v\n", event)
	stmt, err := sr.db.Prepare(INSERT_EVENT_QUERY)
	if err != nil {
		log.Printf("ERepo. Err: %v\n", err.Error())
		return nil, err
	}
	defer stmt.Close()

	log.Printf("ERepo. Inserting values for event: %v => %v, %v\n", event, event.Name, event.Description)
	result, err := stmt.Exec(event.Name, event.Description, event.Location, event.DateTime, event.UserID)
	log.Println("ERepo. Result after executing insert: ", result)
	if err != nil {
		log.Println("ERepo. Error inserting event: ", err.Error())
		return event, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return event, err
	}
	event.ID = id
	return event, nil
}

func (sr *SQLiteEventRepository) Update(ctx context.Context, event *models.Event) (*models.Event, error) {
	if sr.db == nil {
		log.Println("ERepo. Database instance can't be null")
		return nil, errors.New("Database instance is null on EventRepository")
	}
	sr.db.Begin()
	log.Printf("ERepo. Update event. Executing: %v\n", event)
	existing, err := sr.GetByID(ctx, event.ID)
	if err != nil {
		log.Println("Can't updated event: ", err.Error())
		return nil, err
	} else if existing == nil {
		return nil, &RecordNotFoundError{
			entity: models.Event{},
			ID: strconv.FormatInt(event.ID, 10),
		}		
	}
	stmt, err := sr.db.Prepare(UPDATE_EVENT_QUERY)
	if err != nil {
		log.Printf("ERepo. Err: %v\nQUERY: %v", err.Error(), UPDATE_EVENT_QUERY)
		return nil, err
	}
	
	defer stmt.Close()

	log.Printf("ERepo. Updating values for event: %v => %v, %v\n", 
		event, event.Name, event.Description)
	_, err = stmt.Exec(event.Name, event.Description, event.Location, 
		event.DateTime, event.ID)
	log.Println("ERepo. Update evemt executed!")
	if err != nil {
		log.Println("ERepo. Error updating event: ", err.Error())
		return nil, err
	}
	
	return sr.GetByID(ctx, event.ID)
}