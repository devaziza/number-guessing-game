package models

import "time"

type Difficulty string

const (
	Easy   Difficulty = "Easy"
	Medium Difficulty = "Medium"
	Hard   Difficulty = "Hard"
)

type Game struct {
	TargetNumber  int
	MaxAttempts   int
	UsedAttempts  int
	StartTime     time.Time
	Difficulty    Difficulty
	IsWon         bool
}