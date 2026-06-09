package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"rest-api-example/models"
	"strconv"
)

const SELECT_ALL_USERS_QUERY = `SELECT ID, name, login FROM users;`
const INSERT_USER_QUERY = `INSERT INTO users (name, login) VALUES(?, ?)`
const SELECT_USER_BY_ID_QUERY = `SELECT * FROM users WHERE ID = ?`
const DELTE_USER_QUERY = `DELETE FROM users WHERE ID = ?`
const UPDATE_USER_QUERY = `UPDATE users SET
	name = ?, login = ?
	WHERE ID = ?;`

type UserRepository interface {
	GetByID(ctx context.Context, userID int64) (*models.User, error)
	Add(ctx context.Context, user *models.User) (*models.User, error)
	Remove(ctx context.Context, userID int64) error
	GetAll(ctx context.Context) ([]*models.User, error)
	Update(ctx context.Context, user *models.User) (*models.User, error)
}

type SQLiteUserRepository struct {
	db *sql.DB
}

func NewSQLiteUserRepository(db *sql.DB) *SQLiteUserRepository {
	return &SQLiteUserRepository{
		db: db,
	}
}

func (sr *SQLiteUserRepository) Remove(ctx context.Context, userID int64) (error) {
	if sr.db == nil {
		fmt.Println("UserRepository. Database instance can't be null")
		panic("Database instance is null on UserRepository")
	}
	stmt, err := sr.db.Prepare(DELTE_USER_QUERY)
	if err != nil {
		fmt.Printf("UserRepository Err: %v", err.Error())
		return err
	}
	defer stmt.Close()

	fmt.Println("UserRepository Delete values for user: ", userID)
	result, err := stmt.Exec(userID)
	fmt.Println("UserRepository Result after executing delete: ", &result)
	if err != nil {
		fmt.Println("Error executing delete: ", err.Error())
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		fmt.Println("Error getting rows affected: ", err.Error())
		return err
	} else if rows == 0 {
		fmt.Println("No records deleted")
		return &RecordNotFoundError{
			entity: models.User{},
			ID:     strconv.FormatInt(userID, 10),
		}
	}
	return nil
}


func (sr *SQLiteUserRepository) GetByID(ctx context.Context, userID int64) (*models.User, error) {
	if sr.db == nil {
		fmt.Println("UserRepository. Database instance can't be null")
		panic("Database instance is null on UserRepository")
	}

	row := sr.db.QueryRow(SELECT_USER_BY_ID_QUERY, userID)
	var u models.User
	err := row.Scan(&u.ID, &u.Name, &u.Login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Handle the specific case where no user was found
			fmt.Println("No user found with ID:", userID)
			return nil, &RecordNotFoundError{
				entity: models.User{},
				ID: strconv.FormatInt(userID, 10),
			}
		} else {
			// Handle actual database or connection errors
			return nil, err
		}
	}
	return &u, nil
}


func (sr *SQLiteUserRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	fmt.Println("UserRepository.GetAll. Current repo: ", sr.db)
	if sr.db == nil {
		fmt.Println("UserRepository. Database instance can't be null")
		return nil, errors.New("Database instance is null on UserRepository")
	}

	rows, err := sr.db.Query(SELECT_ALL_USERS_QUERY)
	if err != nil {
		fmt.Println(err.Error())
		return []*models.User{}, err
	}
	defer rows.Close()

	var users = []*models.User{}
	for rows.Next() {
		u := models.User{}
		rows.Scan(&u.ID, &u.Name, &u.Login)
		fmt.Println("User row: ", u)
		users = append(users, &u)
	}
	fmt.Println("Final result: ", users)
	return users, nil
}

func (sr *SQLiteUserRepository) Add(ctx context.Context, user *models.User) (*models.User, error) {
	fmt.Println("UserRepository Add. Current repo: ", sr.db)
	if sr.db == nil {
		fmt.Println("UserRepository. Database instance can't be null")
		return nil, errors.New("Database instance is null on UserRepository")
	}
	fmt.Println("UserRepository Add user. Executing...")
	stmt, err := sr.db.Prepare(INSERT_USER_QUERY)
	if err != nil {
		fmt.Printf("UserRepository Err: %v", err.Error())
		return nil, err
	}
	defer stmt.Close()

	fmt.Printf("UserRepository Inserting values for user: %v => %v, %v", user, user.Name, user.Login)
	result, err := stmt.Exec(user.Name, user.Login)
	fmt.Println("UserRepository Result after executing insert: ", result)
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
		fmt.Println("URepo. Database instance can't be null")
		return nil, errors.New("Database instance is null on UserRepository")
	}
	sr.db.Begin()
	fmt.Printf("URepo. Update user. Executing: %v\n", user)
	existing, err := sr.GetByID(ctx, user.ID)
	if err != nil {
		fmt.Println("Can't updated user: ", err.Error())
		return nil, err
	} else if existing == nil {
		return nil, &RecordNotFoundError{
			entity: models.User{},
			ID: strconv.FormatInt(user.ID, 10),
		}		
	}
	stmt, err := sr.db.Prepare(UPDATE_USER_QUERY)
	if err != nil {
		fmt.Printf("URepo. Err: %v\nQUERY: %v", err.Error(), UPDATE_USER_QUERY)
		return nil, err
	}
	
	defer stmt.Close()

	fmt.Printf("URepo. Updating values for user: %v => %v, %v\n", 
		user, user.Name, user.Login)
	_, err = stmt.Exec(user.Name, user.Login, user.ID)
	fmt.Println("URepo. Update evemt executed!")
	if err != nil {
		fmt.Println("URepo. Error updating user: ", err.Error())
		return nil, err
	}
	
	return sr.GetByID(ctx, user.ID)
}