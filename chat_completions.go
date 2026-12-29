package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"omniroute-chat/tools"
	"strings"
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
	Refusal   string           `json:"refusal,omitempty"`
	ToolCalls []tools.ToolCall `json:"tool_calls,omitempty"`
	// if role is tool
	ToolCallID string `json:"tool_call_id,omitempty"`
}

type ChatCompletionReq struct {
	Model           string        `json:"model"`
	ReasoningEffort string        `json:"reasoning_effort"` // how much to 'think'
	Stream          bool          `json:"stream"`           // show the model's response while it's generating
	Temperature     float32       `json:"temperature"`      // the higher the more random
	ToolUsage       string        `json:"tool_choice"`      // none, auto, required, or type:function
	Verbosity       string        `json:"verbosity"`        // low, meduim, high
	Tools           []tools.Tool  `json:"tools"`
	Messages        []ChatMessage `json:"messages"`
}

type ChatCompletionUsage struct {
	CompletionsTokens int `json:"completion_tokens"`
	PromptTokens      int `json:"prompt_tokens"`
	TotalTokens       int `json:"total_tokens"`
}

type ChatCompletionResp struct {
	Id      string `json:"id"`
	Model   string `json:"model"`
	Usage   ChatCompletionUsage
	Choices []struct { // every choice is a generated message my the model
		FinishReason string `json:"finish_reason"` // 'stop' for successful
		Index        int    `json:"index"`
		ChatMessage  `json:"message"`
	}
}

type chatCompletionChunk struct {
	Id      string               `json:"id"`
	Model   string               `json:"model"`
	Usage   *ChatCompletionUsage `json:"usage"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Index        int    `json:"index"`
		Delta        struct {
			Role      string `json:"role"`
			Content   string `json:"content"`
			ToolCalls []struct {
				Index    int    `json:"index"`
				Id       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
}

// Send performs a chat completion request. If streaming is enabled, the stream
// is consumed and reassembled into a regular response; use SendStream to
// receive content chunks as they arrive.
func (reqjson ChatCompletionReq) Send(baseURL, APIkey string) (*ChatCompletionResp, error) {
	return reqjson.send(baseURL, APIkey, nil)
}

// SendStream is like Send, but when streaming is enabled onDelta is called for
// every content delta as it arrives. The returned response contains the full
// reassembled message, tool calls, finish reason and usage.
func (reqjson ChatCompletionReq) SendStream(baseURL, APIkey string, onDelta func(string)) (*ChatCompletionResp, error) {
	return reqjson.send(baseURL, APIkey, onDelta)
}

func (reqjson ChatCompletionReq) send(baseURL, APIkey string, onDelta func(string)) (*ChatCompletionResp, error) {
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
	if reqjson.Stream {
		req.Header.Set("Accept", "text/event-stream")
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respdata, _ := io.ReadAll(resp.Body)
		return nil, errors.New("returned " + resp.Status + "\n" + string(respdata))
	}

	if reqjson.Stream && strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		return readStream(resp.Body, onDelta)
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

func readStream(r io.Reader, onDelta func(string)) (*ChatCompletionResp, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	respjson := &ChatCompletionResp{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			break
		}

		var chunk chatCompletionChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return nil, fmt.Errorf("couldn't unmarshal stream chunk: %w", err)
		}
		if chunk.Model == "keepalive" {
			continue
		}
		if chunk.Id != "" {
			respjson.Id = chunk.Id
		}
		if chunk.Model != "" {
			respjson.Model = chunk.Model
		}
		if chunk.Usage != nil {
			respjson.Usage = *chunk.Usage
		}

		for _, c := range chunk.Choices {
			if c.Index < 0 {
				continue
			}
			for len(respjson.Choices) <= c.Index {
				respjson.Choices = append(respjson.Choices, struct {
					FinishReason string `json:"finish_reason"`
					Index        int    `json:"index"`
					ChatMessage  `json:"message"`
				}{})
			}
			choice := &respjson.Choices[c.Index]
			choice.Index = c.Index
			if c.Delta.Role != "" {
				choice.Role = c.Delta.Role
			}
			if c.Delta.Content != "" {
				choice.Content += c.Delta.Content
				if onDelta != nil {
					onDelta(c.Delta.Content)
				}
			}
			for _, tc := range c.Delta.ToolCalls {
				if tc.Index < 0 {
					continue
				}
				for len(choice.ToolCalls) <= tc.Index {
					choice.ToolCalls = append(choice.ToolCalls, tools.ToolCall{})
				}
				call := &choice.ToolCalls[tc.Index]
				if tc.Id != "" {
					call.ID = tc.Id
				}
				if tc.Type != "" {
					call.Type = tc.Type
				}
				if tc.Function.Name != "" {
					call.Function.Name = tc.Function.Name
				}
				call.Function.Arguments += tc.Function.Arguments
			}
			if c.FinishReason != "" {
				choice.FinishReason = c.FinishReason
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading stream: %w", err)
	}
	return respjson, nil
}
