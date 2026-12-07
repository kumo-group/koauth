package api

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kumo-group/koauth/model/common"
)

func bindJSON(c *gin.Context, value any) bool {
	if err := c.ShouldBindJSON(value); err != nil {
		common.FailWithMessage(err.Error(), c)
		return false
	}
	return true
}

func bindRequiredQueryUUID(c *gin.Context, key string) (uuid.UUID, bool) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		common.FailWithMessage(fmt.Sprintf("%s不能为空", key), c)
		return uuid.Nil, false
	}
	value, err := uuid.Parse(raw)
	if err != nil {
		common.FailWithMessage(fmt.Sprintf("%s格式无效", key), c)
		return uuid.Nil, false
	}
	return value, true
}

func bindOptionalQueryUUID(c *gin.Context, key string) (uuid.UUID, bool) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return uuid.Nil, true
	}
	value, err := uuid.Parse(raw)
	if err != nil {
		common.FailWithMessage(fmt.Sprintf("%s格式无效", key), c)
		return uuid.Nil, false
	}
	return value, true
}

func respondResult(c *gin.Context, data any, err error, successMessage string) {
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithDetailed(data, successMessage, c)
}
