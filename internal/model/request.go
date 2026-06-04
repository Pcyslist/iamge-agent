package model

// AgentRequest 客户端请求
type AgentRequest struct {
	AgentName string  `json:"agentName"`
	Session   Session `json:"session"`
	Data      Data    `json:"data"`
	Tools     []Tool  `json:"tools"`
	Access    Access  `json:"access"`
}

// Session 会话信息
type Session struct {
	SessionId string `json:"sessionId"`
	RequestId string `json:"requestId"`
}

// Data 消息数据
type Data struct {
	Messages []Message `json:"messages"`
}

// Message 消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Tool 工具定义（客户端输入）
type Tool struct {
	AppPkg          string      `json:"appPkg"`
	Channel         string      `json:"channel"`
	Description     string      `json:"description"`
	InputSchema     InputSchema `json:"inputSchema"`
	Name            string      `json:"name"`
	UnderageControl bool        `json:"underageControl"`
}

// InputSchema 输入schema（properties 为扁平的参数列表）
type InputSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]PropertySchema `json:"properties"`
	Required   []string                  `json:"required"`
}

// PropertySchema 属性schema
type PropertySchema struct {
	Type        string                    `json:"type"`
	Description string                    `json:"description"`
	Enum        []interface{}             `json:"enum,omitempty"`
	Properties  map[string]PropertySchema `json:"properties,omitempty"`
	Required    []string                  `json:"required,omitempty"`
}

type Access struct {
	ClientId  string `json:"clientId"`
	ClientVer string `json:"clientVer"`
}

// LLMTool LLM标准工具格式（转换后）
type LLMTool struct {
	Type     string      `json:"type"`
	Function FunctionDef `json:"function"`
}

// FunctionDef 函数定义
type FunctionDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ConvertToLLMFormat 将客户端 Tool 转为 LLM 标准 function-tool 格式
func (t *Tool) ConvertToLLMFormat() *LLMTool {
	properties := make(map[string]interface{}, len(t.InputSchema.Properties))
	for key, prop := range t.InputSchema.Properties {
		item := map[string]interface{}{
			"type":        prop.Type,
			"description": prop.Description,
		}
		if len(prop.Enum) > 0 {
			item["enum"] = prop.Enum
		}
		properties[key] = item
	}

	schemaType := t.InputSchema.Type
	if schemaType == "" {
		schemaType = "object"
	}

	params := map[string]interface{}{
		"type":       schemaType,
		"properties": properties,
		"required":   t.InputSchema.Required,
	}

	return &LLMTool{
		Type: "function",
		Function: FunctionDef{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  params,
		},
	}
}

// TritonRequest Triton KServe格式请求
type TritonRequest struct {
	Inputs []TritonInput `json:"inputs"`
}

// TritonInput Triton输入
type TritonInput struct {
	Name     string   `json:"name"`
	Shape    []int    `json:"shape"`
	Datatype string   `json:"datatype"`
	Data     []string `json:"data"`
}

// TritonResponse Triton响应
type TritonResponse struct {
	Outputs []TritonOutput `json:"outputs"`
}

// TritonOutput Triton输出
type TritonOutput struct {
	Name string   `json:"name"`
	Data []string `json:"data"`
}

// PreprocessInput 前处理输入
type PreprocessInput struct {
	ProcessType string    `json:"PROCESS_TYPE"`
	AgentName   string    `json:"agentName"`
	Session     Session   `json:"session"`
	Data        Data      `json:"data"`
	Tools       []LLMTool `json:"tools"`
}

// PreprocessResult 前处理结果
type PreprocessResult struct {
	Messages  []Message `json:"messages"`
	Tools     []LLMTool `json:"tools"`
	SessionId string    `json:"sessionId"`
	RequestId string    `json:"requestId"`
}

// PostprocessInput 后处理输入
type PostprocessInput struct {
	ProcessType string           `json:"PROCESS_TYPE"`
	ToolCalls   []map[string]any `json:"tool_calls"`
	SessionId   string           `json:"sessionId"`
	RequestId   string           `json:"requestId"`
	UserInput   string           `json:"userInput"`
	ClientVer   string           `json:"clientVer"`
}

// LLMResponse 大模型响应
type LLMResponse struct {
	Choices []Choice `json:"choices"`
}

// Choice 选择项
type Choice struct {
	Message LLMMessage `json:"message"`
}

// LLMMessage 大模型消息
type LLMMessage struct {
	ToolCalls []ToolCall `json:"tool_calls"`
}

// ToolCall 工具调用
type ToolCall struct {
	Function FunctionCall `json:"function"`
}

// FunctionCall 函数调用
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// FinalResponse 最终响应
type FinalResponse struct {
	Model     string       `json:"model"`
	SessionId string       `json:"sessionId"`
	RequestId string       `json:"requestId"`
	Data      ResponseData `json:"data"`
}

// ResponseData 响应数据
type ResponseData struct {
	IsEnd    string        `json:"isEnd"`
	Messages []MessageData `json:"messages"`
}

// MessageData 消息数据
type MessageData struct {
	Role           string      `json:"role"`
	ContentType    string      `json:"contentType"`
	PlanSummary    interface{} `json:"plan_summary,omitempty"`
	GallerySummary string      `json:"gallery_summary,omitempty"`
	PlanInfo       []TaskInfo  `json:"planInfo,omitempty"`
}

// TaskInfo 任务信息
type TaskInfo struct {
	TaskID   int        `json:"taskID"`
	Task     string     `json:"task"`
	TaskType string     `json:"taskType"`
	Tools    []ToolInfo `json:"tools"`
}

// ToolInfo 工具信息
type ToolInfo struct {
	ToolName string                 `json:"toolName"`
	Params   map[string]interface{} `json:"params"`
}
