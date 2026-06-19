package service

import (
	"context"
	"fmt"
	"log"
	"rest-api-example/models"
	"rest-api-example/repository"
	"rest-api-example/utils"

	"github.com/gin-gonic/gin"
)

type UserService struct {
	repo repository.UserRepository
}

func (us *UserService) ValidateCredentials(ctx *gin.Context, user *models.User) (*string, error) {
	log.Println("Validating credentials for user: ", user)
	dbUser, err := us.repo.FindByLogin(ctx, user.Login)
	log.Println("User in DB: ", dbUser)
	if err != nil {
		return nil, err
	}
	var dbHashedPassword = dbUser.Password

	if !utils.CheckPasswordHah(user.Password, dbHashedPassword) {
		return nil, fmt.Errorf("Could not authenticate the user")
	}
	token, err := utils.GenerateToken(dbUser.Login, dbUser.ID)

	if err != nil {
		return nil, fmt.Errorf("Could not authenticate the user")
	}
	return &token, nil
}

func NewUserService(ur repository.UserRepository) *UserService {
	return &UserService{
		repo: ur,
	}
}

func (us *UserService) Remove(ctx context.Context, userID int64) error {
	err := us.repo.Remove(ctx, userID)
	if err != nil {
		log.Printf("Error getting user by ID (%v) users: %v\n", userID, err.Error())
		return err
	}
	return nil
}

func (us *UserService) GetByID(ctx context.Context, userID int64) (*models.User, error) {
	user, err := us.repo.GetByID(ctx, userID)
	if err != nil {
		log.Printf("Error getting user by ID (%v) users: %v\n", userID, err.Error())
		return nil, err
	}
	return user, nil
}

func (us *UserService) Add(ctx context.Context, user *models.User) (*models.User, error) {
	// business logic
	log.Printf("UserService. User before adding: %v\n", user)
	result, err := us.repo.Add(ctx, user)
	log.Printf("UserService. User after adding: %v === result: %v\n", user, &result)
	if err != nil {
		log.Println("Error add user: ", err.Error())
		return user, err
	}
	return result, nil
}

func (us *UserService) GetAll(ctx context.Context) ([]*models.User, error) {
	users, err := us.repo.GetAll(ctx)
	if err != nil {
		log.Println("Error getting all users: ", err.Error())
		return nil, err
	}
	return users, nil
}

func (us *UserService) Update(ctx context.Context, user *models.User, userID int64) (*models.User, error) {
	// business logic
	user.ID = userID
	log.Println("UserService. User before updating: ", user)
	updated, err := us.repo.Update(ctx, user)
	log.Printf("UserService. User after updating: %v === result: %v\n", user, &updated)
	if err != nil {
		log.Println("Error updating user: ", err.Error())
		return user, err
	}
	return updated, nil
}
