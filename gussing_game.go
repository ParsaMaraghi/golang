package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	source := rand.NewSource(time.Now().UnixNano())
	random := rand.New(source)

	//generate a random number between 1 and 100
	target := random.Intn(100) + 1

	//welcome message
	fmt.Println("welcome to the Guessing Game")
	fmt.Println("I have chosen a number between 0 and 100")
	fmt.Println("Can you guess what it is?")

	var guess int
	for {
		fmt.Println("enter your guess: ")
		fmt.Scanln(&guess)

		// Check if the guess is correct
		if guess == target {
			fmt.Println("congratulations! you guess the correct number")
			break
		} else if guess < target {
			fmt.Println("Too low! Try guessing a higher number. ")
		} else {
			fmt.Println("Too high! Try guessing a lower number. ")

		}
	}
}
