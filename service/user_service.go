package service

import (
	"context"
	"fmt"
	"rest-api-example/models"
	"rest-api-example/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(ur repository.UserRepository) *UserService {
	return &UserService{
		repo: ur,
	}
}

func (us *UserService) Remove(ctx context.Context, userID int64) (error) {
	err := us.repo.Remove(ctx, userID)
	if err != nil {
		fmt.Printf("Error getting user by ID (%v) users: %v\n", userID, err.Error())
		return err
	}
	return nil
}

func (us *UserService) GetByID(ctx context.Context, userID int64) (*models.User, error) {
	user, err := us.repo.GetByID(ctx, userID)
	if err != nil {
		fmt.Printf("Error getting user by ID (%v) users: %v\n", userID, err.Error())
		return nil, err
	}
	return user, nil
}

func (us *UserService) Add(ctx context.Context, user *models.User) (*models.User, error) {
	// business logic
	fmt.Printf("UserService. User before adding: %v\n", user)
	result, err := us.repo.Add(ctx, user)
	fmt.Printf("UserService. User after adding: %v === result: %v\n", user, &result)
	if err != nil {
		fmt.Println("Error add user: ", err.Error())
		return user, err
	}
	return result, nil
}

func (us *UserService) GetAll(ctx context.Context) ([]*models.User, error) {
	users, err := us.repo.GetAll(ctx)
	if err != nil {
		fmt.Println("Error getting all users: ", err.Error())
		return nil, err
	}
	return users, nil
}

func (us *UserService) Update(ctx context.Context, user *models.User, userID int64) (*models.User, error) {
	// business logic
	user.ID = userID
	fmt.Println("UserService. User before updating: ", user)
	updated, err := us.repo.Update(ctx, user)
	fmt.Printf("UserService. User after updating: %v === result: %v\n", user, &updated)
	if err != nil {
		fmt.Println("Error updating user: ", err.Error())
		return user, err
	}
	return updated, nil
}

