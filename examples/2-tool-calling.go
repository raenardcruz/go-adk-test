package examples

import (
	"context"
	"fmt"
	"log"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func Example2ToolCalling(ctx context.Context, apiKey string) {
	agentTools := &genai.Tool{
		FunctionDeclarations: []*genai.FunctionDeclaration{
			{
				Name:        "GetWeather",
				Description: "Get the weather for a specific location",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"location": {
							Type: genai.TypeString,
						},
					},
				},
			},
		},
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash") // using 2.0 flash as 2.5 flash might be typo or preview
	model.Tools = []*genai.Tool{agentTools}

	session := model.StartChat()

	resp, err := session.SendMessage(ctx, genai.Text("What is the weather like in Singapore?"))
	if err != nil {
		log.Fatal(err)
	}

	for _, cand := range resp.Candidates {
		for _, part := range cand.Content.Parts {
			// Check if the response is a function call
			if funcCall, ok := part.(genai.FunctionCall); ok {
				fmt.Println(part)
				loc := funcCall.Args["location"].(string)
				weatherInput := WeatherInput{
					Location: loc,
				}
				weatherOutput, err := GetWeather(ctx, weatherInput)
				if err != nil {
					log.Fatal(err)
				}

				resp, err := session.SendMessage(ctx, genai.FunctionResponse{
					Name: funcCall.Name,
					Response: map[string]any{
						"temp":     weatherOutput.Temp,
						"forecast": weatherOutput.Forecast,
					},
				})
				if err != nil {
					log.Fatal(err)
				}
				for _, cand := range resp.Candidates {
					for _, part := range cand.Content.Parts {
						fmt.Println(part)
					}
				}
			} else if text, ok := part.(genai.Text); ok {
				fmt.Println(text)
			}
		}
	}
}

type WeatherInput struct {
	Location string `json:"location"`
}

type WeatherOutput struct {
	Temp     int    `json:"temp"`
	Forecast string `json:"forecast"`
}

// Example Tool: Hard coded return type. You can add any logic here.
func GetWeather(ctx context.Context, input WeatherInput) (WeatherOutput, error) {
	return WeatherOutput{
		Temp:     25,
		Forecast: fmt.Sprintf("It would be sunny on %s", input.Location),
	}, nil
}
