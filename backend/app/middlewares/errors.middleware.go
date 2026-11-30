package middlewares

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		var appErr *exceptions.AppError
		if errors.As(err, &appErr) {
			body := gin.H{"message": appErr.Message, "code": appErr.Code}
			if len(appErr.Details) > 0 {
				body["details"] = appErr.Details
			}
			c.JSON(appErr.Status, body)
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
	}
}
