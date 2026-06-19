package models

type User struct {
	ID    int64
	Name  string `binding:"required"`
	Login string `binding:"required"`
	Password string `binding:"required"`
}
