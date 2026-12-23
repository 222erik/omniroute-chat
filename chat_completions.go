package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

// explanation of tools:
// there are three places that tools belong, in 'tools', in 'ToolCalls' in ChatMessage with role 'assistant', or in 'content' in 'ChatMessage' with role 'tool'
// the 'tools' define the tool's Usage
// the 'ToolCalls' is when the assistant have called a tool
// the 'content' with role 'tool' is the returned by the tool

type ChatMessage struct {
	Content    *string    `json:"content"`
	Role       string     `json:"role"`
	Name       string     `json:"name,omitempty"`
	Refusal    string     `json:"refusal,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolCallFunc `json:"function"`
}

type ToolCallFunc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// example of tool:
// {
//     "type": "function",
//     "name": "get_horoscope",
//     "strict": true,
//     "description": "Get today's horoscope for an astrological sign.",
//     "parameters": {
//         "type": "object",
//         "properties": {
//             "sign": {
//                 "type": "string",
//                 "description": "An astrological sign like Taurus or Aquarius",
//             },
//         },
//         "required": ["sign"],
//         "additionalProperties": false,
//     },
// }

type Tool struct {
	Type     string      `json:"type"`
	Function ToolFuncDef `json:"function"`
}

type ToolFuncDef struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Parameters  Parameters `json:"parameters"`
	Strict      bool       `json:"strict,omitempty"`
}

type Parameters struct {
	Type                 string                   `json:"type"`
	Properties           map[string]ParameterDesc `json:"properties"`
	Required             []string                 `json:"required,omitempty"`
	AdditionalProperties bool                     `json:"additionalProperties,omitempty"`
}

type ParameterDesc struct {
	Type        string   `json:"type"`
	Description string   `json:"description,omitempty"`
	Enum        []string `json:"enum,omitempty"`
}

type ChatCompletionReq struct {
	Model           string        `json:"model"`
	ReasoningEffort string        `json:"reasoning_effort,omitempty"`
	Stream          bool          `json:"stream,omitempty"`
	Temperature     *float32      `json:"temperature,omitempty"`
	ToolChoice      any           `json:"tool_choice,omitempty"`
	Verbosity       string        `json:"verbosity,omitempty"`
	Tools           []Tool        `json:"tools,omitempty"`
	Messages        []ChatMessage `json:"messages"`
}

type ChatCompletionResp struct {
	Id    string `json:"id"`
	Model string `json:"model"`
	Usage struct {
		CompletionTokens int `json:"completion_tokens"`
		PromptTokens     int `json:"prompt_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Choices []struct {
		FinishReason string      `json:"finish_reason"`
		Index        int         `json:"index"`
		Message      ChatMessage `json:"message"`
	} `json:"choices"`
}

func (reqjson ChatCompletionReq) Send(baseURL, APIkey string) (*ChatCompletionResp, error) {
	client := http.Client{
		Timeout: 600 * time.Second,
	}

	reqbyte, err := json.Marshal(reqjson)
	if err != nil {
		return nil, errors.New("couldn't marshal json")
	}
	req, err := http.NewRequest("POST", baseURL+"/chat/completions", bytes.NewReader(reqbyte))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+APIkey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respdata, _ := io.ReadAll(resp.Body)
		return nil, errors.New("returned " + resp.Status + "\n" + string(respdata))
	}
	respdata, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.New("couldn't read response data")
	}
	var respjson ChatCompletionResp
	err = json.Unmarshal(respdata, &respjson)
	if err != nil {
		return nil, errors.New("couldn't unmarshal response")
	}
	return &respjson, nil
}
