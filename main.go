package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	for {
		var userInput string
		fmt.Println("введите С для старта и В для выхода")
		q, err := fmt.Scan(&userInput)
		if err != nil {
			log.Fatal(err)
		}
		if q != 1 {
			fmt.Println("Некорректный ввод!")
		}

		userInput = strings.ToLower(userInput)
		if userInput == "в" {
			os.Exit(0)
		}

		if userInput == "с" {
			startGame()
		}

	}
}

func startGame() {
	mistakeCounter := 0
	var word = ""
	var guessed []string
	var allLetters []string

	for {

		if len(word) == 0 {
			word = getWord()
		}
		var mask = getMask(word, guessed)

		if !strings.ContainsRune(mask, '*') {
			fmt.Println("Вы победили!")
			break
		}

		fmt.Println("Отгадайте слово: " + mask)

		if len(allLetters) != 0 {
			letters := fmt.Sprint(allLetters)
			fmt.Println("Были использованы следующие буквы: " + letters)
		}
		var userInput string
		fmt.Println("Введите букву:")
		_, err := fmt.Scan(&userInput)
		if err != nil {
			log.Fatal(err)
		}

		userInput = strings.ToLower(userInput)

		if slices.Contains(allLetters, userInput) {
			fmt.Println("Буква уже была использована! Введите новую букву")
			continue
		}

		if !validateInput(userInput) {
			fmt.Println("Некорректный ввод!")
			continue
		}

		allLetters = append(allLetters, userInput)

		if strings.Contains(word, userInput) {
			guessed = append(guessed, userInput)
		} else {
			mistakeCounter++
			fmt.Println(getPictureStatus(mistakeCounter))
		}

		if mistakeCounter == 7 {
			fmt.Println("Вы проиграли! Игра завершена!")
			fmt.Println("Загаданное слово: " + word)
			break
		}
	}

}
func validateInput(input string) bool {
	input = strings.ToLower(input)
	if utf8.RuneCountInString(input) != 1 {
		return false
	}
	letter, _ := utf8.DecodeRuneInString(input)
	if !unicode.Is(unicode.Cyrillic, letter) {
		return false
	}
	return true
}

func getMask(word string, letters []string) string {
	if len(letters) == 0 {
		var builder strings.Builder
		length := utf8.RuneCountInString(word)
		for i := 0; i < length; i++ {
			builder.WriteString("*")
		}
		return builder.String()
	}

	var maskBuilder strings.Builder

	for _, letter := range word {
		if slices.Contains(letters, string(letter)) {
			maskBuilder.WriteRune(letter)
		} else {
			maskBuilder.WriteRune('*')
		}
	}
	return maskBuilder.String()
}

func getWord() string {
	rand.Int()
	file, err := os.ReadFile("hangman_ru.txt")
	if err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(bytes.NewReader(file))
	words := make([]string, 0, 5000)
	for scanner.Scan() {
		line := scanner.Text()
		words = append(words, line)
	}
	length := len(words)
	id := rand.IntN(length)

	return words[id]
}

func getPictureStatus(mistakes int) string {
	switch mistakes {
	case 1:
		return `
  +---+
  |   |
      |
      |
      |
      |
=========
		`
	case 2:
		return `
  +---+
  |   |
  O   |
      |
      |
      |
=========
`
	case 3:
		return `
  +---+
  |   |
  O   |
  |   |
      |
      |
=========
`
	case 4:
		return `
  +---+
  |   |
  O   |
 /|   |
      |
      |
=========
`
	case 5:
		return `
  +---+
  |   |
  O   |
 /|\  |
      |
      |
=========`
	case 6:
		return `
  +---+
  |   |
  O   |
 /|\  |
 /    |
      |
=========
`
	}
	return ""
}
