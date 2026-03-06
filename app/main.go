package main

import (
    "context"
    "encoding/json"
    "flag"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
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
    baseURL := os.Getenv("OPENROUTER_BASE_URL")
    if baseURL == "" {
        baseURL = "https://openrouter.ai/api/v1"
    }
    if apiKey == "" {
        panic("Env variable OPENROUTER_API_KEY not found")
    }

    client := openai.NewClient(
        option.WithAPIKey(apiKey),
        option.WithBaseURL(baseURL),
    )

    // Initial user message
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
    for round := 0; round < 5; round++ {
        resp, err := client.Chat.Completions.New(
            context.Background(),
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
                    openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
                    Name: "Write",
                    Description: openai.String("Write content to a file"),
                    Parameters: openai.FunctionParameters{
                        "type": "object",
                        "properties": map[string]any{
                            "file_path": map[string]any{
                             "type": "string",
                             "description": "The path of the file to write to",
                            
                        },
                         "content":map[string]any{
                            "type": "string",
                            "description": "The content to write to the file",
                        },
                    },
                        "required": []string{"file_path","content"},
                    
   
    
                    },
                }),
                openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
                    Name: "Bash",
                    Description: openai.String("Execute a shell command"),
                    Parameters: openai.Functionparameters{
                        "type": "object",
                        "properties": map[string]any{
                            "command": map[string]any{
                                "type": "string",
                                "description": "The command to execute",
                            },
                        },
                        "required": []string{'command'},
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

        // No tool calls → final answer
        if len(msg.ToolCalls) == 0 {
            fmt.Print(msg.Content)
            return
        }

        // Append assistant message that contains the tool calls
        messages = append(messages, choice.Message.ToParam())

        // Execute each tool call and append tool_result messages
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
            } else if tc.Function.Name == "Write"{

                var args struct{
                    FilePath string `json:"file_path"`
                    Content string `json:"content"`
                }
                if err:= json.Unmarshal([]byte(tc.Function.Arguments),&args); err!=nil{
                    result = fmt.Sprintf("error parsing args: %v", err)
                } else{
                    dir := filepath.Dir(args.FilePath)
                    if err:= os.MkdirAll(dir,0755); err!= nil{
                        result = fmt.Sprintf("error creating directories: %v", err)
                    } else if err:= os.WriteFile(args.FilePath, []byte(args.Content),0644); err!= nil{
                        result = fmt.Sprintf("error writing file: %v", err)
                    } else{
                        result = fmt.Sprintf("Successfully wrote to %s", args.FilePath)
                    }
                    
                }
            } else if tc.Function.Name == "Bash"{
                var args struct{
                    Command string `json:"command"`
                }
                if err:= jsonUnmarshal([]byte(tc.Function.Arguments), &args); err!= nil{
                    result = fmt.Sprintf("error parsing args: %v",err)
                } else{
                    cmd:=exec.Command("sh","-c",args.Command)
                    output, err := cmd.CombinedOutput()
                    if err!= nil{
                        result = fmt.Sprintf("error: %v\n%s",err ,string(output))
                    } else{
                        result = string(output)
                    }
                }
            }


            else {
                result = "unknown tool"
            }

            messages = append(messages, openai.ChatCompletionMessageParamUnion{
                OfTool: &openai.ChatCompletionToolMessageParam{
                    ToolCallID: tc.ID,
                    Content: openai.ChatCompletionToolMessageParamContentUnion{
                        OfString: openai.String(result),
                    },
                },
            })
        }
        // loop again with updated messages
    }

    fmt.Println("Maximum tool call rounds reached")
}

