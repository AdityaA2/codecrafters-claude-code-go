package main

import (
	"context"
	"flag"
	"fmt"
	"os"
    "encoding/json"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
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

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))
	resp, err := client.Chat.Completions.New(context.Background(),
		openai.ChatCompletionNewParams{
			Model: "anthropic/claude-haiku-4.5",
			Messages: []openai.ChatCompletionMessageParamUnion{
				{
					OfUser: &openai.ChatCompletionUserMessageParam{
						Content: openai.ChatCompletionUserMessageParamContentUnion{
							OfString: openai.String(prompt),
						},
					},
				},
			},
            Tools: []openai.ChatCompletionToolUnionParam{
                openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
        Name:        "Read",
        Description: openai.String("Read and return the contents of a file"),
        Parameters: openai.FunctionParameters{
          "type": "object",
          "properties": map[string]any{
            "file_path": map[string]any{
              "type":        "string",
              "description": "The path to the file to read",
            },
          },
          "required": []string{"file_path"},
        },
      }),
    },
  },
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if len(resp.Choices) == 0 {
		panic("No choices in response")
	}

  

// Build initial messages array
messages := []openai.ChatCompletionMessageParamUnion{
    {
        OfUser: &openai.ChatCompletionUserMessageParam{
            Content: openai.ChatCompletionUserMessageParamContentUnion{
                OfString: openai.String(prompt),
            },
        },
    },
}

// Agent loop
for {
    resp, err := client.Chat.Completions.New(context.Background(),
        openai.ChatCompletionNewParams{
            Model:    "anthropic/claude-haiku-4.5",
            Messages: messages,
            Tools: []openai.ChatCompletionToolUnionParam{
                openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
                    Name:        "Read",
                    Description: openai.String("Read and return the contents of a file"),
                    Parameters: openai.FunctionParameters{
                        "type": "object",
                        "properties": map[string]any{
                            "file_path": map[string]any{
                                "type":        "string",
                                "description": "The path to the file to read",
                            },
                        },
                        "required": []string{"file_path"},
                    },
                }),
            },
        },
    )
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\n", err)
        os.Exit(1)
    }
    if len(resp.Choices) == 0 {
        panic("No choices in response")
    }

    choice := resp.Choices[0]
    msg := choice.Message

    // Final answer: no tool calls
    if len(msg.ToolCalls) == 0 {
        fmt.Print(msg.Content)
        return
    }

    // Instead of trying to set ToolCalls on the assistant message,
    // just append a plain assistant message (content often empty here).
 // Append assistant message that includes the tool calls
    messages = append(messages, openai.ChatCompletionMessageParamUnion{
        OfAssistant: &openai.ChatCompletionAssistantMessageParam{
            ToolCalls: msg.ToolCalls,
        Content: openai.ChatCompletionAssistantMessageParamContentUnion{
            OfString: openai.String(msg.Content),
        },
    },
})



    // Execute each tool call and append results
    for _, tc := range msg.ToolCalls {
        var result string
        if tc.Function.Name == "Read" {
            var args struct {
                FilePath string `json:"file_path"`
            }
            if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
                result = fmt.Sprintf("error parsing args: %v", err)
            } else {
                data, err := os.ReadFile(args.FilePath)
                if err != nil {
                    result = fmt.Sprintf("error reading file: %v", err)
                } else {
                    result = string(data)
                }
            }
        } else {
            result = "unknown tool"
        }

        // Append tool result message
        messages = append(messages, openai.ChatCompletionMessageParamUnion{
            OfTool: &openai.ChatCompletionToolMessageParam{
                ToolCallID: tc.ID,
                Content: openai.ChatCompletionToolMessageParamContentUnion{
                    OfString: openai.String(result),
                },
            },
        })
    }
}

}
