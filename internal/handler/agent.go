package handler

import (
	"net/http"

	"com.hihonor.imageagent/internal/model"
	"com.hihonor.imageagent/internal/service"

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
	var req model.AgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Process(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
