package checkers

import (
	"context"
	"strconv"

	"github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
)

type ExistCheckFn func(ctx context.Context, id uint) (bool, error)

func Exist(check ExistCheckFn, log *zap.Logger, paramKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		param := c.Param(paramKey)
		id, err := strconv.ParseUint(param, 0, 64)
		if err != nil {
			err = errors.NewFieldValidationError(paramKey, "must be a number", "value_error", param)
			httperror.HandleError(c, err, log)
			return
		}
		ok, err := check(c.Request.Context(), uint(id))
		if err != nil {
			httperror.HandleError(c, err, log)
			return
		}

		if !ok {
			err = errors.NewNotFoundError("id not found", paramKey, param)
			httperror.HandleError(c, err, log)
			return
		}
		c.Next()

	}
}
