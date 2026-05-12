package usecase

import (
	"math/rand"
	"number-guessing/models"
	"time"
)

type GameUseCase struct {
	Game *models.Game
}

func NewGameUsecase() *GameUseCase {
	return &GameUseCase{}
}

func (u *GameUseCase) StartGame(level int) *models.Game {
	var attempts int
	var diffName models.Difficulty

	switch level {
	case 1:
		attempts, diffName = 10, models.Easy
	case 2:
		attempts, diffName = 5, models.Medium
	case 3:
		attempts, diffName = 3, models.Hard
	default:
		attempts, diffName = 5, models.Medium
	}

	rand.Seed(time.Now().UnixNano())
	u.Game = &models.Game{
		TargetNumber: rand.Intn(100) + 1,
		MaxAttempts:  attempts,
		Difficulty:   diffName,
		StartTime:    time.Now(),
	}
	return u.Game
}

func (u *GameUseCase) MakeGuess(guess int) (string, bool) {
	if u.Game == nil {
		return "Game not started. Please start a new game.", false
	}
	u.Game.UsedAttempts++ 
	if guess == u.Game.TargetNumber {
		u.Game.IsWon = true
		return "Correct", true
	}
	if u.Game.UsedAttempts >= u.Game.MaxAttempts {
		return "Out of attempts", true
	}
	if guess < u.Game.TargetNumber {
		return "Greater", false
	}
	return "Less", false
}

func (u *GameUseCase) GetDuration() time.Duration {
	return time.Since(u.Game.StartTime)
}