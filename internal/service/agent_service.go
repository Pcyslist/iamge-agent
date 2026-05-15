package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"com.hihonor.imageagent/internal/config"
	"com.hihonor.imageagent/internal/model"
)

// AgentService 代理服务
type AgentService struct {
	config     *config.Config
	httpClient *http.Client
}

// NewAgentService 创建服务实例
func NewAgentService(cfg *config.Config) *AgentService {
	return &AgentService{
		config:     cfg,
		httpClient: &http.Client{},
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

// Preprocess 调用Triton前处理
func (s *AgentService) Preprocess(req *model.AgentRequest) (*model.PreprocessResult, error) {
	input := model.PreprocessInput{
		ProcessType: "preprocess",
		AgentName:   req.AgentName,
		Session:     req.Session,
		Data:        req.Data,
		Tools:       req.Tools,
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
func (s *AgentService) CallLLM(preResult *model.PreprocessResult) ([]interface{}, error) {
	reqBody := map[string]interface{}{
		"model":      s.config.Doubao.Model,
		"messages":   preResult.Messages,
		"tools":      preResult.Tools,
		"tool_choice": "auto",
		"max_tokens": 512,
		"temperature": 0.0,
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", s.config.Doubao.URL+"/chat/completions", bytes.NewReader(reqBytes))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.config.Doubao.APIKey)

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("llm api error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var llmResp model.LLMResponse
	if err := json.Unmarshal(body, &llmResp); err != nil {
		return nil, err
	}

	// 提取tool_calls，格式: [["tool_name", {params}], ...]
	var toolCalls []interface{}
	if len(llmResp.Choices) > 0 && len(llmResp.Choices[0].Message.ToolCalls) > 0 {
		for _, tc := range llmResp.Choices[0].Message.ToolCalls {
			var params map[string]interface{}
			if err := json.Unmarshal([]byte(tc.Function.Arguments), &params); err != nil {
				params = make(map[string]interface{})
			}
			toolCalls = append(toolCalls, []interface{}{tc.Function.Name, params})
		}
	}

	return toolCalls, nil
}

// Postprocess 调用Triton后处理
func (s *AgentService) Postprocess(toolCalls []interface{}, sessionId, requestId, userInput string) (*model.FinalResponse, error) {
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

// callTriton 调用Triton服务
func (s *AgentService) callTriton(req *model.TritonRequest, result interface{}) error {
	reqBytes, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequest("POST", s.config.Triton.URL, bytes.NewReader(reqBytes))
	if err != nil {
		return err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("triton error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var tritonResp model.TritonResponse
	if err := json.Unmarshal(body, &tritonResp); err != nil {
		return err
	}

	if len(tritonResp.Outputs) == 0 || len(tritonResp.Outputs[0].Data) == 0 {
		return fmt.Errorf("empty triton response")
	}

	return json.Unmarshal([]byte(tritonResp.Outputs[0].Data[0]), result)
}