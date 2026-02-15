package examples

import (
	"context"
	"fmt"
	"log"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func Example1BasicPrompt(ctx context.Context, apiKey string) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")

	session := model.StartChat()

	resp, err := session.SendMessage(ctx, genai.Text("Can you tell me a facinating fact about golang?"))
	if err != nil {
		log.Fatal(err)
	}

	for _, cand := range resp.Candidates {
		for _, part := range cand.Content.Parts {
			fmt.Println(part)
		}
	}
}
