package main

import (
	"fmt"
	"log"
	"net/http"

	"com.hihonor.imageagent/internal/config"
	"com.hihonor.imageagent/internal/handler"
	"com.hihonor.imageagent/internal/service"
	"com.hihonor.imageagent/pkgs/httpx"
	"com.hihonor.imageagent/pkgs/riskcontrol"
	_ "com.hihonor.imageagent/pkgs/trace"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := riskcontrol.New(config.Get().RiskControl, nil, nil); err != nil {
		log.Fatalf("start risk control: %v", err)
	}

	agentSvc := service.NewAgentService(config.Get())
	agentHandler := handler.NewAgentHandler(agentSvc)

	headers := []string{config.HeaderXTraceID}
	r := httpx.NewServer("AgentService", headers, config.HeaderXAll)
	// r.Use(service.AuthMiddleware())

	r.GET("/agent/v1/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello world",
		})
	})

	r.POST("/agent/v1/process", agentHandler.Process)

	r.Run(fmt.Sprintf(":%d", config.Get().Server.Port))
}
