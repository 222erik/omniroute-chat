package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"omniroute-chat/tools"
	"os"
	"slices"
	"strconv"
	"time"

	tenv "github.com/muesli/termenv"
)

type RespModels struct {
	Object string `json:"object"`
	Data   []struct {
		Id           string `json:"id"`
		Created      int    `json:"created"`
		Object       string `json:"object"`
		OwnedBy      string `json:"owned_by"`
		ShutdownDate string `json:"shutdown_date"`
	} `json:"data"`
}

func (r *RespModels) Get(burl, apikey string) {
	client := &http.Client{
		Timeout: time.Minute,
	}

	req, err := http.NewRequest("GET", burl+"/models", nil)
	if err != nil {
		panic(err)
	}
	req.Header.Add("Authorization", "Bearer "+apikey)

	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Fatal("staus isn't ok")
	}

	err = json.NewDecoder(resp.Body).Decode(r)
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	BaseURL := os.Getenv("OMNIROUTE_BASE_URL")
	if BaseURL == "" {
		fmt.Println("base URL not set")
		BaseURL = "http://localhost:20128/v1"
	}

	APIKey := os.Getenv("OMNIROUTE_API_KEY")
	if APIKey == "" {
		fmt.Println("no API key given")
		os.Exit(1)
	}

	output := tenv.NewOutput(os.Stdout)
	output.ClearScreen()

	options := []string{
		"List all models",
		"Chat with a model",
		"Embed something",
		"Exit",
	}

	for {
		for i, s := range options {
			fmt.Println(strconv.FormatInt(int64(i+1), 10)+".", s)
		}
		fmt.Print("What do you want to do? : ")

		var ans string
		n, err := fmt.Scanf("%s", &ans)
		if err != nil {
			if err == io.EOF {
				os.Exit(0)
			}
			fmt.Println("please enter valid number")
			continue
		}
		if n == 0 {
			fmt.Println("please enter valid number")
			continue
		}
		fmt.Println()
		option, err := strconv.Atoi(ans)
		if err != nil || (option < 1 || option > len(options)) {
			fmt.Println("please enter valid number")
			continue
		}

		output.ClearScreen()
		ExecuteCommand(option, output, BaseURL, APIKey)
		output.ClearScreen()
	}
}

func ExecuteCommand(c int, output *tenv.Output, baseurl, apikey string) {
	if c == 4 {
		os.Exit(0)
	}
	var models RespModels
	models.Get(baseurl, apikey)
	var modelsList []string
	leng := len(models.Data)
	for i := range leng {
		modelsList = append(modelsList, models.Data[i].Id)
	}
	switch c {
	case 1:
		for i := range leng {
			fmt.Println(modelsList[leng-i-1])
		}
		time.Sleep(1000) // doesn't exit immediately
		s := output.String("press enter when done")
		fmt.Println(s.Foreground(output.Color("#FFDDDD")))
		fmt.Scanln()
	case 2:
		var messages []ChatMessage
		messages = append(messages, ChatMessage{Role: "system", Content: "You are a helpful assistant."})
		var model string
		resoning := "none"
		stream := false
		temperature := 1
		toolusage := "auto"
		verbosity := "low"
		tools, agentTools := tools.GetTools()

		for {
			fmt.Print("Enter model ID: ")
			fmt.Scanf("%s", &model)
			if !slices.Contains(modelsList, model) {
				fmt.Println("sorry, that isn't an available model")
				continue
			} else {
				fmt.Println()
				break
			}
		}

		var req ChatCompletionReq
		req.Model = model
		req.ReasoningEffort = resoning
		req.Stream = stream
		req.Temperature = float32(temperature)
		req.ToolUsage = toolusage
		req.Verbosity = verbosity
		req.Messages = messages
		req.Tools = tools

		fmt.Println("type 'exit' to quit")
		scanner := bufio.NewScanner(os.Stdin)
		expectingPrompt := true
		for {
			if expectingPrompt {
				s := output.String(">>> ")
				fmt.Print(s.Foreground(output.Color("#FFDDDD")))
				var prompt string
				scanner.Scan()
				prompt = scanner.Text()
				if prompt == "" {
					continue
				}
				if prompt == "exit" {
					break
				}
				messages = append(messages, ChatMessage{Role: "user", Content: prompt})
			}

			req.Messages = messages
			resp, err := req.Send(baseurl, apikey)
			if err != nil {
				errstr := output.String(err.Error())
				fmt.Println(errstr.Foreground(output.Color("#FF8888")))
				continue
			}

			if len(resp.Choices) == 0 {
				fmt.Println("no choices returned")
				continue
			}
			choice := resp.Choices[0]
			respstr := output.String(choice.Content)
			fmt.Println(respstr.Foreground(output.Color("#AAAAFF")))

			messages = append(messages, choice.ChatMessage)
			expectingPrompt = true
			if choice.FinishReason == "tool_calls" {
				toolcalls := messages[len(messages)-1].ToolCalls
				for _, tc := range toolcalls {
					fmt.Println(output.String(fmt.Sprintf("called %s tool", tc.Function.Name)).Foreground(output.Color("#888888")))
					tool, ok := agentTools[tc.Function.Name]
					if !ok {
						errMsg := fmt.Sprintf("unknown tool: %s", tc.Function.Name)
						fmt.Println(output.String(errMsg).Foreground(output.Color("#FF8888")))
						messages = append(messages, ChatMessage{Content: errMsg, Role: "tool", Name: tc.Function.Name, ToolCallID: tc.ID})
						continue
					}
					result, err := tool.Execute(tc)
					if err != nil {
						fmt.Println(output.String(fmt.Sprintf("error with tool execution: %v", err)).Foreground(output.Color("#FF8888")))
						result = fmt.Sprintf("tool execution failed: %v", err)
					}
					messages = append(messages, ChatMessage{Content: fmt.Sprint(result), Role: "tool", Name: tc.Function.Name, ToolCallID: tc.ID})
				}
				expectingPrompt = false
			} else {
				fmt.Println(output.String(fmt.Sprintf("model: %s", resp.Model)).Foreground(output.Color("#DDFFDD")))
				fmt.Println(output.String(fmt.Sprintf("done because: %s", choice.FinishReason)).Foreground(output.Color("#DDFFDD")))
				fmt.Println(output.String("usage:").Foreground(output.Color("#DDFFDD")))
				fmt.Println(output.String(fmt.Sprintf("prompt: %d tokens", resp.Usage.PromptTokens)).Foreground(output.Color("#DDFFDD")))
				fmt.Println(output.String(fmt.Sprintf("completion: %d tokens", resp.Usage.CompletionsTokens)).Foreground(output.Color("#DDFFDD")))
				fmt.Println(output.String(fmt.Sprintf("total: %d tokens", resp.Usage.TotalTokens)).Foreground(output.Color("#DDFFDD")))
				fmt.Println()
			}
		}
	case 3:
		model := "ollama-local/embeddinggemma"
		autoselect := true
		var dimensions int
		format := "float"

		for !autoselect {
			fmt.Print("Enter model ID: ")
			fmt.Scanf("%s", &model)
			if !slices.Contains(modelsList, model) {
				fmt.Println("sorry, that isn't an available model")
				continue
			} else {
				fmt.Println()
				break
			}
		}

		for dimensions == 0 {
			fmt.Print("enter num of dimensions: ")
			_, err := fmt.Scanf("%d", &dimensions)
			if err != nil {
				fmt.Scanln()
				continue
			}
			fmt.Println()
		}

		var req EmbeddingsReq
		req.Model = model
		req.Dimensions = dimensions
		req.EncodingFormat = format

		fmt.Println("type 'exit' to quit")
		fmt.Println("enter text to embed")
		scanner := bufio.NewScanner(os.Stdin)

		for {
			s := output.String(">>> ")
			fmt.Print(s.Foreground(output.Color("#FFDDDD")))
			var prompt string
			scanner.Scan()
			prompt = scanner.Text()
			if prompt == "exit" {
				break
			}
			req.Prompt = prompt

			resp, err := req.Send(baseurl, apikey)
			if err != nil {
				errstr := output.String(err.Error())
				fmt.Println(errstr.Foreground(output.Color("#FF8888")))
				continue
			}

			if len(resp.Data) == 0 {
				fmt.Println("no embedding returned")
				continue
			}
			embedding := resp.Data[0]
			for i, val := range embedding.Embedding {
				respstr := output.String(strconv.FormatFloat(float64(val), 'f', -1, 32))
				fmt.Println(i, respstr.Foreground(output.Color("#CCCCFF")))
			}

			fmt.Println(output.String("usage:").Foreground(output.Color("#DDFFDD")))
			fmt.Println(output.String(fmt.Sprintf("prompt: %d tokens", resp.Usage.PromptTokens)).Foreground(output.Color("#DDFFDD")))
			fmt.Println(output.String(fmt.Sprintf("total: %d tokens", resp.Usage.TotalTokens)).Foreground(output.Color("#DDFFDD")))
		}
	case 4:
		os.Exit(0)
	}
}
