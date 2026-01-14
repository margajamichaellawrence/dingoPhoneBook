package main

import (
	"github.com/margajamichaellawrence/dingoPhoneBook/di"
	"github.com/sarulabs/dingo/v4"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run di/gen/main.go <output-path>")
	}

	outputDir := os.Args[1]
	err := dingo.GenerateContainer((*di.Provider)(nil), outputDir)
	if err != nil {
		log.Fatalf("Error generating container: %v", err)
	}
	log.Println("Dingo container generated successfully at:", outputDir)
}
