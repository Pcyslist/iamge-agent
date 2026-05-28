package main

import (
	"fmt"
	"net/http"

	"com.hihonor.imageagent/internal/config"
	"com.hihonor.imageagent/internal/handler"
	"com.hihonor.imageagent/internal/service"
	"com.hihonor.imageagent/pkgs/httpx"
	_ "com.hihonor.imageagent/pkgs/trace"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 创建服务和处理器
	agentSvc := service.NewAgentService(cfg)
	agentHandler := handler.NewAgentHandler(agentSvc)

	headers := []string{config.HeaderXTraceID}
	r := httpx.NewServer("AgentService", headers, config.HeaderXAll)

	// 注册路由
	r.GET("/agent/v1/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello world",
		})
	})

	r.POST("/agent/v1/process", agentHandler.Process)

	r.Run(fmt.Sprintf(":%d", cfg.Server.Port))
}
