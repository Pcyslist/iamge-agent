package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"com.hihonor.imageagent/internal/config"
	"com.hihonor.imageagent/internal/handler"
	"com.hihonor.imageagent/internal/service"
	"com.hihonor.imageagent/pkgs/httpx"
	"com.hihonor.imageagent/pkgs/riskcontrol"
	_ "com.hihonor.imageagent/pkgs/trace"
)

func main() {
	if err := riskcontrol.New(config.Get().RiskControl, nil, nil); err != nil {
		log.Fatalf("start risk control: %v", err)
	}

	agentSvc := service.NewAgentService(config.Get())
	agentHandler := handler.NewAgentHandler(agentSvc)

	headers := [][]string{config.HeaderXTraceID}
	r := httpx.NewServer("AgentService", headers, config.HeaderXAll)

	v1 := r.Group("/agent/v1")
	v1.Use(service.AuthMiddleware())
	v1.POST("/process", agentHandler.Process)

	r.GET("/agent/healthz", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.Run(fmt.Sprintf(":%d", config.Get().Server.Port))
}
