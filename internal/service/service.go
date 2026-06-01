package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"com.hihonor.imageagent/internal/config"
	"com.hihonor.imageagent/internal/errorx"
	"com.hihonor.imageagent/internal/model"
	"com.hihonor.imageagent/pkgs/httpx"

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
func (s *AgentService) Process(ctx context.Context, req *model.AgentRequest) (*model.FinalResponse, error) {
	// 获取用户输入
	userInput := ""
	if len(req.Data.Messages) > 0 {
		userInput = req.Data.Messages[0].Content
	}

	// 1. 前处理
	preResult, err := s.Preprocess(ctx, req)
	if err != nil {
		return nil, err
	}

	// 2. 调用大模型
	toolCalls, err := s.CallLLM(ctx, preResult)
	if err != nil {
		return nil, errorx.ErrRequestLLM.WithErr(err)
	}

	// 3. 后处理
	finalResult, err := s.Postprocess(ctx, toolCalls, preResult.SessionId, preResult.RequestId, userInput)
	if err != nil {
		return nil, err
	}

	return finalResult, nil
}

// Preprocess 调用Triton前处理（不使用代理）
func (s *AgentService) Preprocess(ctx context.Context, req *model.AgentRequest) (*model.PreprocessResult, error) {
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
		return nil, fmt.Errorf("preprocess: marshal input: %w", err)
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
	if err := s.callTriton(ctx, &tritonReq, &result); err != nil {
		return nil, errorx.ErrRequestLLM.WithErr(fmt.Errorf("preprocess: %w", err))
	}

	return &result, nil
}

// CallLLM 调用大模型
func (s *AgentService) CallLLM(ctx context.Context, preResult *model.PreprocessResult) ([]any, error) {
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
	req := httpx.GetClient().
		R().SetContext(ctx).
		SetRetryCount(3).
		SetHeader("Authorization", "Bearer "+llmCfg.APIKey).
		SetBodyJsonMarshal(reqBody).
		SetSuccessResult(&llmResp)
	for _, header := range llmCfg.Headers {
		kv := strings.SplitN(header, "=", 2)
		if len(kv) == 2 {
			req.SetHeader(kv[0], kv[1])
		}
	}

	resp, err := req.Post(llmCfg.Host + "/chat/completions")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("status=%d, body=%s", resp.StatusCode, resp.String())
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
func (s *AgentService) Postprocess(ctx context.Context, toolCalls []any, sessionId, requestId, userInput string) (*model.FinalResponse, error) {
	input := model.PostprocessInput{
		ProcessType: "postprocess",
		ToolCalls:   toolCalls,
		SessionId:   sessionId,
		RequestId:   requestId,
		UserInput:   userInput,
	}

	inputBytes, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("postprocess: marshal input, %w", err)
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
	if err := s.callTriton(ctx, &tritonReq, &result); err != nil {
		return nil, errorx.ErrRequestLLM.WithErr(fmt.Errorf("postprocess: %w", err))
	}

	if len(result.Data.Messages) == 0 {
		return nil, errorx.ErrInstructionUnsupported
	}

	return &result, nil
}

// callTriton 调用Triton服务（使用不代理的客户端）
func (s *AgentService) callTriton(ctx context.Context, req *model.TritonRequest, result any) error {
	var tritonResp model.TritonResponse
	resp, err := httpx.GetNoProxyClient().
		R().SetContext(ctx).
		SetRetryCount(3).
		SetBodyJsonMarshal(req).
		SetSuccessResult(&tritonResp).
		Post(s.config.Triton.Host)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if !resp.IsSuccessState() {
		return fmt.Errorf("status=%d, body=%s", resp.StatusCode, resp.String())
	}

	if len(tritonResp.Outputs) == 0 || len(tritonResp.Outputs[0].Data) == 0 {
		return fmt.Errorf("empty triton response")
	}

	// fmt.Printf("triton input: %s\n", string(mastJsonMarshal(req)))
	// fmt.Printf("triton output: %s\n", tritonResp.Outputs[0].Data[0])
	return json.Unmarshal([]byte(tritonResp.Outputs[0].Data[0]), result)
}
