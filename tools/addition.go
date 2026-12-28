package tools

import "encoding/json"

type AdditionToolParams struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type AdditionTool struct {
	Tool
	params AdditionToolParams
}

func (a AdditionTool) Execute(tc ToolCall) (any, error) {
	err := json.Unmarshal([]byte(tc.Function.Arguments), &a.params)
	if err != nil {
		return 0, err
	}
	return a.params.X + a.params.Y, nil
}

func NewAdditionTool() AdditionTool {
	additionFunctionParamsProperties := map[string]ParameterDesc{
		"x": {Type: "int32", Desc: "the first number"},
		"y": {Type: "int32", Desc: "the second number"},
	}
	additionFunctionParams := Parameters{Type: "object", Required: []string{"x", "y"}, Properties: additionFunctionParamsProperties}
	additionFunction := ToolFunciton{Name: "addition", Description: "adds two integers", Strict: true, Parameters: additionFunctionParams}
	additionTool := AdditionTool{Tool: Tool{Type: "function", Function: additionFunction}}
	return additionTool
}
