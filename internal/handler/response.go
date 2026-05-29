package handler

import (
	"github.com/gin-gonic/gin"

	"com.hihonor.imageagent/internal/errorx"
)

func Err(c *gin.Context, err error) {
	_ = c.Error(err)

	dme := errorx.FromError(err)
	c.JSON(dme.StatusCode, dme)
}

func ErrWith(c *gin.Context, err error, data any) {
	_ = c.Error(err)

	dme := errorx.FromError(err)
	dme.Data = data
	c.JSON(dme.StatusCode, dme)
}

func OK(c *gin.Context, data any) {
	dme := errorx.Success
	if data != nil {
		dme.Data = data
	}
	c.JSON(dme.StatusCode, dme)
}
