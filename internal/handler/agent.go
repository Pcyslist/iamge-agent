package handler

import (
	"net/http"

	"com.hihonor.imageagent/internal/errorx"
	"com.hihonor.imageagent/internal/model"
	"com.hihonor.imageagent/internal/service"
	"com.hihonor.imageagent/pkgs/riskcontrol"

	"github.com/gin-gonic/gin"
)

// AgentHandler 代理处理器
type AgentHandler struct {
	service *service.AgentService
}

// NewAgentHandler 创建处理器
func NewAgentHandler(svc *service.AgentService) *AgentHandler {
	return &AgentHandler{service: svc}
}

// Process 处理请求
func (h *AgentHandler) Process(c *gin.Context) {
	ctx := c.Request.Context()

	var req model.AgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Err(c, errorx.ErrInvalidParameter.WithErr(err))
		return
	}

	if len(req.Data.Messages) == 0 {
		Err(c, errorx.ErrInvalidParameter.WithDetail("data.messages is required"))
		return
	}
	if req.Data.Messages[0].Content == "" {
		Err(c, errorx.ErrInvalidParameter.WithDetail("data.messages[0].content is required"))
		return
	}

	idRes := riskcontrol.GetClient().IdentityText(ctx, req.Data.Messages[0].Content)
	if idRes != riskcontrol.ResultAccept && idRes != riskcontrol.ResultUnknown {
		Err(c, errorx.ErrRiskControl.WithDetail("user prompt: %s", req.Data.Messages[0].Content))
		return
	}

	result, err := h.service.Process(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
