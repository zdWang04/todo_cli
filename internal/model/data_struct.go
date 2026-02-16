package model

import (
	"time"
)

type ItemLevel int

const (
	Unknown ItemLevel = iota
	Minor
	Major
	Critical
)

type ToDoItem struct {
	Level       ItemLevel
	Title       string
	Desc        string
	CreatedTime time.Time
	Done        bool
}

type ToDoList []ToDoItem
