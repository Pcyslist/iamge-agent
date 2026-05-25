package service

import (
	"encoding/json"
	"fmt"

	"com.hihonor.imageagent/internal/config"
	"com.hihonor.imageagent/internal/model"

	"github.com/imroc/req/v3"
)

// AgentService 代理服务
type AgentService struct {
	config       *config.Config
	tritonClient *req.Client
	llmClient    *req.Client
}

// NewAgentService 创建服务实例
func NewAgentService(cfg *config.Config) *AgentService {
	// Triton客户端：明确不使用代理
	tritonClient := req.C().SetProxy(nil)

	// LLM客户端
	llmClient := req.C()

	return &AgentService{
		config:       cfg,
		tritonClient: tritonClient,
		llmClient:    llmClient,
	}
}

// Process 处理完整流程
func (s *AgentService) Process(req *model.AgentRequest) (*model.FinalResponse, error) {
	// 获取用户输入
	userInput := ""
	if len(req.Data.Messages) > 0 {
		userInput = req.Data.Messages[0].Content
	}

	// 1. 前处理
	preResult, err := s.Preprocess(req)
	if err != nil {
		return nil, fmt.Errorf("preprocess failed: %w", err)
	}

	// 2. 调用大模型
	toolCalls, err := s.CallLLM(preResult)
	if err != nil {
		return nil, fmt.Errorf("llm call failed: %w", err)
	}

	// 3. 后处理
	finalResult, err := s.Postprocess(toolCalls, preResult.SessionId, preResult.RequestId, userInput)
	if err != nil {
		return nil, fmt.Errorf("postprocess failed: %w", err)
	}

	return finalResult, nil
}

// Preprocess 调用Triton前处理（不使用代理）
func (s *AgentService) Preprocess(req *model.AgentRequest) (*model.PreprocessResult, error) {
	// 转换Tool格式为LLM标准格式
	llmTools := make([]model.LLMTool, len(req.Tools))
	for i, tool := range req.Tools {
		llmTools[i] = *tool.ConvertToLLMFormat()
	}

	input := model.PreprocessInput{
		ProcessType: "preprocess",
		AgentName:   req.AgentName,
		Session:     req.Session,
		Data:        req.Data,
		Tools:       llmTools,
	}

	inputBytes, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	tritonReq := model.TritonRequest{
		Inputs: []model.TritonInput{
			{
				Name:     "INPUT_DATA",
				Shape:    []int{1},
				Datatype: "BYTES",
				Data:     []string{string(inputBytes)},
			},
		},
	}

	var result model.PreprocessResult
	if err := s.callTriton(&tritonReq, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CallLLM 调用大模型
func (s *AgentService) CallLLM(preResult *model.PreprocessResult) ([]any, error) {
	llmCfg := s.config.GetActiveLLM()

	reqBody := map[string]any{
		"model":       llmCfg.Model,
		"messages":    preResult.Messages,
		"tools":       preResult.Tools,
		"tool_choice": "auto",
		"max_tokens":  512,
		"temperature": 0.0,
	}

	var llmResp model.LLMResponse
	resp, err := s.llmClient.R().
		SetHeader("Authorization", "Bearer "+llmCfg.APIKey).
		SetBodyJsonMarshal(reqBody).
		SetSuccessResult(&llmResp).
		Post(llmCfg.URL + "/chat/completions")

	if err != nil {
		return nil, err
	}

	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("llm api error: status=%d, body=%s", resp.StatusCode, resp.String())
	}

	// 提取tool_calls，格式: [["tool_name", {params}], ...]
	var toolCalls []any
	if len(llmResp.Choices) > 0 && len(llmResp.Choices[0].Message.ToolCalls) > 0 {
		for _, tc := range llmResp.Choices[0].Message.ToolCalls {
			var params map[string]any
			if err := json.Unmarshal([]byte(tc.Function.Arguments), &params); err != nil {
				params = make(map[string]any)
			}
			toolCalls = append(toolCalls, []any{tc.Function.Name, params})
		}
	}

	return toolCalls, nil
}

// Postprocess 调用Triton后处理（不使用代理）
func (s *AgentService) Postprocess(toolCalls []any, sessionId, requestId, userInput string) (*model.FinalResponse, error) {
	input := model.PostprocessInput{
		ProcessType: "postprocess",
		ToolCalls:   toolCalls,
		SessionId:   sessionId,
		RequestId:   requestId,
		UserInput:   userInput,
	}

	inputBytes, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	tritonReq := model.TritonRequest{
		Inputs: []model.TritonInput{
			{
				Name:     "INPUT_DATA",
				Shape:    []int{1},
				Datatype: "BYTES",
				Data:     []string{string(inputBytes)},
			},
		},
	}

	var result model.FinalResponse
	if err := s.callTriton(&tritonReq, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// callTriton 调用Triton服务（使用不代理的客户端）
func (s *AgentService) callTriton(req *model.TritonRequest, result any) error {
	var tritonResp model.TritonResponse
	resp, err := s.tritonClient.R().
		SetBodyJsonMarshal(req).
		SetSuccessResult(&tritonResp).
		Post(s.config.Triton.URL)

	if err != nil {
		return err
	}

	if !resp.IsSuccessState() {
		return fmt.Errorf("triton error: status=%d, body=%s", resp.StatusCode, resp.String())
	}

	if len(tritonResp.Outputs) == 0 || len(tritonResp.Outputs[0].Data) == 0 {
		return fmt.Errorf("empty triton response")
	}

	fmt.Printf("triton input: %s\n", string(mastJsonMarshal(req)))
	fmt.Printf("triton output: %s\n", tritonResp.Outputs[0].Data[0])
	return json.Unmarshal([]byte(tritonResp.Outputs[0].Data[0]), result)
}

func mastJsonMarshal(obj any) []byte {
	data, _ := json.Marshal(obj)
	return data
}
