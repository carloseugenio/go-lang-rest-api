package repository

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"fmt"
	"github.com/gin-gonic/gin"
	"rest-api-example/models"
	"rest-api-example/utils"
	"strconv"
)

const SELECT_ALL_USERS_QUERY = `SELECT ID, name, login, password FROM users;`
const INSERT_USER_QUERY = `INSERT INTO users (name, login, password) VALUES(?, ?, ?)`
const SELECT_USER_BY_ID_QUERY = `SELECT * FROM users WHERE ID = ?`
const SELECT_USER_BY_LOGIN_QUERY = `SELECT * FROM users WHERE login = ?`
const DELTE_USER_QUERY = `DELETE FROM users WHERE ID = ?`
const UPDATE_USER_QUERY = `UPDATE users SET
	name = ?, login = ?, password = ?
	WHERE ID = ?;`

type UserRepository interface {
	GetByID(ctx context.Context, userID int64) (*models.User, error)
	Add(ctx context.Context, user *models.User) (*models.User, error)
	Remove(ctx context.Context, userID int64) error
	GetAll(ctx context.Context) ([]*models.User, error)
	Update(ctx context.Context, user *models.User) (*models.User, error)
	FindByLogin(ctx *gin.Context, login string) (*models.User, error)
}

func (sr *SQLiteUserRepository) FindByLogin(ctx *gin.Context, login string) (*models.User, error) {
	if sr.db == nil {
		log.Println("UserRepository. Database instance can't be null")
		panic("Database instance is null on UserRepository")
	}

	row := sr.db.QueryRow(SELECT_USER_BY_LOGIN_QUERY, login)
	var u models.User
	err := row.Scan(&u.ID, &u.Name, &u.Login, &u.Password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Handle the specific case where no user was found
			log.Println("No user found with login:", login)
			return nil, fmt.Errorf("User not found for login %v", login)
		} else {
			// Handle actual database or connection errors
			return nil, err
		}
	}
	return &u, nil
}

type SQLiteUserRepository struct {
	db *sql.DB
}

func NewSQLiteUserRepository(db *sql.DB) *SQLiteUserRepository {
	return &SQLiteUserRepository{
		db: db,
	}
}

func (sr *SQLiteUserRepository) Remove(ctx context.Context, userID int64) error {
	if sr.db == nil {
		log.Println("UserRepository. Database instance can't be null")
		panic("Database instance is null on UserRepository")
	}
	stmt, err := sr.db.Prepare(DELTE_USER_QUERY)
	if err != nil {
		log.Printf("UserRepository Err: %v", err.Error())
		return err
	}
	defer stmt.Close()

	log.Println("UserRepository Delete values for user: ", userID)
	result, err := stmt.Exec(userID)
	log.Println("UserRepository Result after executing delete: ", &result)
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
			entity: models.User{},
			ID:     strconv.FormatInt(userID, 10),
		}
	}
	return nil
}

func (sr *SQLiteUserRepository) GetByID(ctx context.Context, userID int64) (*models.User, error) {
	if sr.db == nil {
		log.Println("UserRepository. Database instance can't be null")
		panic("Database instance is null on UserRepository")
	}

	row := sr.db.QueryRow(SELECT_USER_BY_ID_QUERY, userID)
	var u models.User
	err := row.Scan(&u.ID, &u.Name, &u.Login, &u.Password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Handle the specific case where no user was found
			log.Println("No user found with ID:", userID)
			return nil, &RecordNotFoundError{
				entity: models.User{},
				ID:     strconv.FormatInt(userID, 10),
			}
		} else {
			// Handle actual database or connection errors
			return nil, err
		}
	}
	return &u, nil
}

func (sr *SQLiteUserRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	log.Println("UserRepository.GetAll. Current repo: ", sr.db)
	if sr.db == nil {
		log.Println("UserRepository. Database instance can't be null")
		return nil, errors.New("Database instance is null on UserRepository")
	}

	rows, err := sr.db.Query(SELECT_ALL_USERS_QUERY)
	if err != nil {
		log.Println(err.Error())
		return []*models.User{}, err
	}
	defer rows.Close()

	var users = []*models.User{}
	for rows.Next() {
		u := models.User{}
		rows.Scan(&u.ID, &u.Name, &u.Login, &u.Password)
		log.Println("User row: ", u)
		users = append(users, &u)
	}
	log.Println("Final result: ", users)
	return users, nil
}

func (sr *SQLiteUserRepository) Add(ctx context.Context, user *models.User) (*models.User, error) {
	log.Println("UserRepository Add. Current repo: ", sr.db)
	if sr.db == nil {
		log.Println("UserRepository. Database instance can't be null")
		return nil, errors.New("Database instance is null on UserRepository")
	}
	log.Println("UserRepository Add user. Executing...")
	stmt, err := sr.db.Prepare(INSERT_USER_QUERY)
	if err != nil {
		log.Printf("UserRepository Err: %v", err.Error())
		return nil, err
	}
	defer stmt.Close()

	log.Printf("UserRepository Inserting values for user: %v => %v, %v, %v", user, user.Name, user.Login, user.Password)
	hashed, err := utils.HashPassword(user.Password)
	if err != nil {
		return nil, err
	}
	result, err := stmt.Exec(user.Name, user.Login, hashed)
	log.Println("UserRepository Result after executing insert: ", result)
	if err != nil {
		return user, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return user, err
	}
	user.ID = id
	return user, nil
}

func (sr *SQLiteUserRepository) Update(ctx context.Context, user *models.User) (*models.User, error) {
	if sr.db == nil {
		log.Println("URepo. Database instance can't be null")
		return nil, errors.New("Database instance is null on UserRepository")
	}
	sr.db.Begin()
	log.Printf("URepo. Update user. Executing: %v\n", user)
	existing, err := sr.GetByID(ctx, user.ID)
	if err != nil {
		log.Println("Can't updated user: ", err.Error())
		return nil, err
	} else if existing == nil {
		return nil, &RecordNotFoundError{
			entity: models.User{},
			ID:     strconv.FormatInt(user.ID, 10),
		}
	}
	stmt, err := sr.db.Prepare(UPDATE_USER_QUERY)
	if err != nil {
		log.Printf("URepo. Err: %v\nQUERY: %v", err.Error(), UPDATE_USER_QUERY)
		return nil, err
	}

	defer stmt.Close()

	log.Printf("URepo. Updating values for user: %v => %v, %v, %v\n",
		user, user.Name, user.Login, user.Password)
	hashed, err := utils.HashPassword(user.Password)
	if err != nil {
		return nil, err
	}
	_, err = stmt.Exec(user.Name, user.Login, hashed, user.ID)
	log.Println("URepo. Update evemt executed!")
	if err != nil {
		log.Println("URepo. Error updating user: ", err.Error())
		return nil, err
	}

	return sr.GetByID(ctx, user.ID)
}
