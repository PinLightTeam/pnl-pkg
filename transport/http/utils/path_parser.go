package utils

import (
	"strconv"

	"github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/gin-gonic/gin"
)

func ParsePathParams(c *gin.Context, key string) (uint, error) {
	param := c.Param(key)

	value, err := strconv.ParseUint(param, 0, 64)
	if err != nil {
		return 0, errors.NewFieldValidationError(key, key+" must be a number", "value_error", param)
	}
	return uint(value), nil
}
