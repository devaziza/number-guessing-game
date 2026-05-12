package main

import (
	"number-guessing/delivery"
	"number-guessing/usecase"
)

func main() {
	gameUsecase := usecase.NewGameUsecase()
	handler := delivery.CLIHandler{Usecase: gameUsecase}

	handler.Run()
}