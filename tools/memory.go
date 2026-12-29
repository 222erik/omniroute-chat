package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type MemoryToolParams struct {
	Subcommand string `json:"subcommand"`
	Content    string `json:"content"`
}

type MemoryTool struct {
	Tool
	content []string
}

func (a MemoryTool) Save(filename string) {
	data, err := json.MarshalIndent(a.content, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "couldn't marshal memory:", err)
		return
	}
	if err := os.WriteFile(filename, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "couldn't save memory:", err)
	}
}

func (a *MemoryTool) Restore(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			a.content = []string{}
			return
		}
		fmt.Fprintln(os.Stderr, "couldn't read memory:", err)
		return
	}
	var content []string
	if err := json.Unmarshal(data, &content); err != nil {
		fmt.Fprintln(os.Stderr, "couldn't unmarshal memory:", err)
		return
	}
	a.content = content
}

func (a *MemoryTool) Execute(tc ToolCall) (any, error) {
	var params MemoryToolParams
	err := json.Unmarshal([]byte(tc.Function.Arguments), &params)
	if err != nil {
		return 0, err
	}
	switch params.Subcommand {
	case "add":
		a.content = append(a.content, params.Content)
		a.Save(".AgentMemory.json")
		return "added new note", nil
	case "read":
		a.Restore(".AgentMemory.json")
		return a.content, nil
	case "clear":
		a.content = []string{}
		a.Save(".AgentMemory.json")
		return "all notes are removed", nil
	}
	return "that isn't a valid subcommand", fmt.Errorf("no valid subcommand: %s", params.Subcommand)
}

func NewMemoryTool() *MemoryTool {
	memoryFunctionParamsProperties := map[string]ParameterDesc{
		"content":    {Type: "string", Desc: "the new note to remember, used only when adding a new note"},
		"subcommand": {Type: "string", Desc: "what to actually do. This can be: 'add', 'read', or 'clear'. The add subcommand adds a makes a new note, read reads all the notes, and clear deleted all the notes"},
	}
	memoryFunctionParams := Parameters{Type: "object", Required: []string{}, Properties: memoryFunctionParamsProperties}
	memoryFunction := ToolFunciton{Name: "memory", Description: "The tool for handling notes. Create a new note whenever you need to remember something.", Strict: false, Parameters: memoryFunctionParams}
	memoryTool := MemoryTool{Tool: Tool{Type: "function", Function: memoryFunction}}
	return &memoryTool
}
