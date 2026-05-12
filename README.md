# Number Guessing Game

A command-line number guessing game built with Go. Try to guess the randomly generated number within the given attempts!

## Features

- **Multiple Difficulty Levels**: Choose between Easy, Medium, and Hard difficulty
- **Attempt Tracking**: Track your attempts and see how many guesses you have left
- **Timer**: Measure how quickly you can complete the game
- **CLI Interface**: Interactive command-line interface for easy gameplay

## Difficulty Levels

- **Easy**: Higher max attempts, wider number range
- **Medium**: Moderate attempts and range
- **Hard**: Fewer attempts, challenging gameplay

## Getting Started

### Prerequisites

- Go 1.16 or higher

### Installation

1. Clone the repository
2. Navigate to the project directory
3. Build and run the game:

```bash
go run cmd/main.go
```

## Project Structure

```
.
├── cmd/
│   └── main.go          # Application entry point
├── models/
│   └── game.go          # Game data structures
├── usecase/
│   └── game_usecase.go  # Game logic
├── delivery/
│   └── cli.go           # CLI interface
└── go.mod               # Go module file
```

## How to Play

1. Run the application
2. Select your desired difficulty level
3. The game will generate a random number
4. Enter your guesses
5. Receive feedback if your guess is too high or too low
6. Try to guess the number within the given attempts
7. Your time and attempts will be recorded

## Resources

For more information about this project structure and requirements, visit:
https://roadmap.sh/projects/number-guessing-game

## License

MIT
