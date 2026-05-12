package delivery

import (
	"fmt"
	"number-guessing/usecase"
	"time"
)

type CLIHandler struct {
	Usecase *usecase.GameUseCase
}

func (h *CLIHandler) Run() {
	fmt.Println("Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")

	fmt.Print("\nPlease select the difficulty level:\n1. Easy (10 chances)\n2. Medium (5 chances)\n3. Hard (3 chances)\nEnter your choice: ")
	var diff int
	fmt.Scan(&diff)

	game := h.Usecase.StartGame(diff)
	fmt.Printf("\nGreat! You have selected the %s difficulty level. Let's start the game!\n", game.Difficulty)

	for {
		fmt.Print("\nEnter your guess: ")
		var guess int
		fmt.Scan(&guess)

		result, _ := h.Usecase.MakeGuess(guess)

		if result == "Correct" {
			duration := h.Usecase.GetDuration()
			fmt.Printf("Congratulations! You guessed the correct number in %d attempts and %v!\n", game.UsedAttempts, duration.Round(time.Second))
			break
		} else if result == "Out of attempts" {
			fmt.Printf("Game Over! You've run out of chances. The correct number was: %d\n", game.TargetNumber)
			break
		} else {
			// "The number is greater than 50" ýa-da "The number is less than 50"
			fmt.Printf("Incorrect! The number is %s than %d.\n", translateResult(result), guess)
		}
	}
}

func translateResult(res string) string {
	if res == "Greater" {
		return "greater"
	}
	return "less"
}
