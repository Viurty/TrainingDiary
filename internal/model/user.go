package model

type User struct {
	ID     int64  `json:"id" db:"id"`
	Name   string `json:"name" db:"name"`
	Height int64  `json:"height" db:"height"`
	Weight int64  `json:"weight" db:"weight"`
}
