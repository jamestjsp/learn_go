package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	greeting, err := greet("it")

	if err != nil {
		fmt.Println("unknown language")
		return
	}

	fmt.Println(greeting)
}

func greet(lang string) (string, error) {

	greetings := map[string]string{
		"en": "Hello, Universe!",
		"id": "Halo, Semesta!",
		"it": "Ciao, Universo!",
		"sw": "Hej, Universum!",
	}

	if greeting, ok := greetings[strings.ToLower(lang)]; ok {
		return greeting, nil
	}
	err := errors.New("unknown language")
	return "", err
}
