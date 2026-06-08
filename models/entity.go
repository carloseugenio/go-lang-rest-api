package models

type Entity interface{
	Save() (Entity, error)
}