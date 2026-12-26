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
	Content string `json:"content"`
	Role    string `json:"role"`
	Name    string `json:"name,omitempty"`
	// Refusal and toolcalls can only belong to the assistant
	Refusal    string     `json:"refusal,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"` // messages with role 'tool'
}

type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"` // always 'function'
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Arguments string `json:"arguments"`
	Name      string `json:"name"`
}

// example of tool
// {
//     "type": "function",
//     "name": "get_horoscope",
//     "strict": True,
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
//         "additionalProperties": False,
//     },
// },

type Tool struct {
	Type     string       `json:"type"` // always 'function'
	Function ToolFunciton `json:"function"`
}

type ToolFunciton struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  `json:"parameters,omitempty"`
	Strict      bool `json:"strict"`
}

type Parameters struct {
	Type                 string                   `json:"type"`                 // always "object"
	Properties           map[string]ParameterDesc `json:"properties"`           // example: "x": {"type": "string", "description": "a value"}. The properties of a parameter is at the ParameterDesc struct
	Required             []string                 `json:"required"`             // the required params
	AdditionalProperties bool                     `json:"additionalProperties"` // false
}

type ParameterDesc struct {
	Type string `json:"type"`
	Desc string `json:"description"`
}

type ChatCompletionReq struct {
	Model           string        `json:"model"`
	ReasoningEffort string        `json:"reasoning_effort"` // how much to 'think'
	Stream          bool          `json:"stream"`           // show the model's response while it's generating
	Temperature     float32       `json:"temperature"`      // the higher the more random
	ToolUsage       string        `json:"tool_choice"`      // none, auto, required, or type:function
	Verbosity       string        `json:"verbosity"`        // low, meduim, high
	Tools           []Tool        `json:"tools"`
	Messages        []ChatMessage `json:"messages"`
}

type ChatCompletionResp struct {
	Id    string `json:"id"`
	Model string `json:"model"`
	Usage struct {
		CompletionsTokens int `json:"completion_tokens"`
		PromptTokens      int `json:"prompt_tokens"`
		TotalTokens       int `json:"total_tokens"`
	}
	Choices []struct { // every choice is a generated message my the model
		FinishReason string `json:"finish_reason"` // 'stop' for successful
		Index        int    `json:"index"`
		ChatMessage  `json:"message"`
	}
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
