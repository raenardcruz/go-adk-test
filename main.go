package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"go-adk/examples"

	"github.com/joho/godotenv"
)

const (
	agentName = "GopherBot"
	version   = "1.0"
)

type Example struct {
	Name        string
	Description string
	Run         func(context.Context, string)
}

var examplesMapping = map[string]Example{
	"1": {
		Name:        "Basic Prompt",
		Description: "Simple request to Gemini",
		Run:         examples.Example1BasicPrompt,
	},
	"2": {
		Name:        "Tool Calling",
		Description: "Demonstrates function calling capability",
		Run:         examples.Example2ToolCalling,
	},
}

func main() {
	initializeEnvironment()

	log.Printf("Initializing %s... Version %s\n", agentName, version)
	greetUser("Developer")
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatalf("Please set the GEMINI_API_KEY environment variable.")
	}

	// Start of Agent
	ctx := context.Background()

	var keys []string
	for k := range examplesMapping {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nAvailable Examples:")
		for _, k := range keys {
			ex := examplesMapping[k]
			fmt.Printf("[%s] %s: %s\n", k, ex.Name, ex.Description)
		}
		fmt.Print("\nEnter example number to run (or 'q' to quit): ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "q" {
			fmt.Println("Goodbye!")
			break
		}

		if example, ok := examplesMapping[input]; ok {
			fmt.Printf("\n--- Running Example %s: %s ---\n", input, example.Name)
			example.Run(ctx, apiKey)
			fmt.Println("\n--- Example Finished ---")
		} else {
			fmt.Println("Invalid selection, please try again.")
		}
	}
}

func initializeEnvironment() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}
}

func greetUser(name string) {
	log.Printf("Hello, %s! Let us build some agents.\n", name)
}
