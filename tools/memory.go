package tools

import (
	"encoding/json"
	"fmt"
)

type MemoryToolParams struct {
	Subcommand string `json:"subcommand"`
	Content    string `json:"content"`
}

type MemoryTool struct {
	Tool
	params  MemoryToolParams
	content []string
}

func (a *MemoryTool) Execute(tc ToolCall) (any, error) {
	err := json.Unmarshal([]byte(tc.Function.Arguments), &a.params)
	if err != nil {
		return 0, err
	}
	switch a.params.Subcommand {
	case "add":
		a.content = append(a.content, a.params.Content)
		return "added new note", nil
	case "read":
		return a.content, nil
	case "clear":
		a.content = []string{}
		return "all notes are removed", nil
	}
	return "that isn't a valid subcommand", fmt.Errorf("no valid subcommand", a.params.Subcommand)
}

func NewMemoryTool() *MemoryTool {
	memoryFunctionParamsProperties := map[string]ParameterDesc{
		"content":    {Type: "string", Desc: "the new note to remember, used only when adding a new note"},
		"subcommand": {Type: "string", Desc: "what to actually do. This can be: 'add', 'read', or 'clear'. The add subcommand adds a makes a new note, read reads all the notes, and clear deleted all the notes"},
	}
	memoryFunctionParams := Parameters{Type: "object", Required: []string{}, Properties: memoryFunctionParamsProperties}
	memoryFunction := ToolFunciton{Name: "memory", Description: "The tool for handling notes. Create a new note whenever you need to remember something.", Strict: true, Parameters: memoryFunctionParams}
	memoryTool := MemoryTool{Tool: Tool{Type: "function", Function: memoryFunction}}
	return &memoryTool
}
