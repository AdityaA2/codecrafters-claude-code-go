package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/internal/adapter"
	"github.com/codecrafters-io/claude-code-starter-go/internal/tools"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

func main() {

	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	toolManager := tools.NewManager()
	toolManager.Register(&tools.ReadTool{})

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.UserMessage(prompt),
	}

	for round := 0; round < 5; round++ {
		params := openai.ChatCompletionNewParams{
			Model:    shared.ChatModel("anthropic/claude-haiku-4.5"),
			Messages: messages,
		}

		if toolDefs := toolManager.ToDefinitions(); len(toolDefs) > 0 {
			params.Tools = adapter.ToOpenAITools(toolDefs)
		}

		resp, err := client.Chat.Completions.New(context.Background(), params)

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}

		choice := resp.Choices[0]

		messages = append(messages, choice.Message.ToParam())

		if len(choice.Message.ToolCalls) == 0 {
			fmt.Print(choice.Message.Content)
			return
		}

		for _, toolCall := range choice.Message.ToolCalls {
			toolName := toolCall.Function.Name
			toolInput := toolCall.Function.Arguments

			result, err := toolManager.ExecuteCall(toolName, toolInput)
			if err != nil {
				result = fmt.Sprintf("Error: %v", err)
			}

			messages = append(messages, openai.ToolMessage(result, toolCall.ID))
		}
	}

	fmt.Println("Maximum tool call rounds reached")
}
