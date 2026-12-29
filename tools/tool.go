package tools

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

type AgentTool interface {
	Execute(ToolCall) (any, error) // executes the tool
}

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

func GetTools() ([]Tool, map[string]AgentTool) {
	addition := NewAdditionTool()
	memory := NewMemoryTool()
	return []Tool{addition.Tool, memory.Tool}, map[string]AgentTool{
		"addition": addition,
		"memory":   memory,
	}
}
