package main

import (
	"fmt"
)

const (
	spanish            = "Spanish"
	french             = "French"
	russian            = "Russian"
	englishHelloPrefix = "Hello, "
	spanishHelloPrefix = "Hola, "
	frenchHelloPrefix  = "Bonjour, "
	russianHelloPrefix = "Привет, "
	frenchWorld        = "Monde"
	spanishWorld       = "Mundo"
	englishWorld       = "World"
	russianWorld       = "Мир"
)

func Hello(name, language string) string {
	if name == "" {
		name = greetingWorld(language)
	}

	return greetingPrefix(language) + name
}

func greetingPrefix(language string) (prefix string) {
	switch language {
	case french:
		prefix = frenchHelloPrefix
	case spanish:
		prefix = spanishHelloPrefix
	case russian:
		prefix = russianHelloPrefix
	default:
		prefix = englishHelloPrefix
	}
	return
}

func greetingWorld(language string) (world string) {
	switch language {
	case french:
		world = frenchWorld
	case spanish:
		world = spanishWorld
	case russian:
		world = russianWorld
	default:
		world = englishWorld
	}
	return
}

func main() {
	fmt.Println(Hello("", "French"))
}
