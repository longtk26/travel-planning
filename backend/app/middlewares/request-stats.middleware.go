package middlewares

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestRecorder counts API requests for the admin pages. Implemented by the admin module.
type RequestRecorder interface {
	Record(method, route string, status int, duration time.Duration)
}

const adminRoutes = "/api/v1/admin"

// RequestStats records every request by its route pattern, never its real path (ids, search text). The admin's own
// requests are left out. It must run before the other middlewares so their refusals (429, 401) count too.
func RequestStats(recorder RequestRecorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		started, finished := time.Now(), false
		defer func() {
			route, method, status := c.FullPath(), c.Request.Method, c.Writer.Status()
			if strings.HasPrefix(route, adminRoutes) {
				return
			}
			if route == "" {
				route = "(no route)"
			}
			switch method {
			case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions:
			default:
				method = "OTHER" // clients choose the method: keep the number of rows bounded
			}
			if !finished {
				status = http.StatusInternalServerError // a panic: Recovery answers 500 after this runs
			}
			recorder.Record(method, route, status, time.Since(started))
		}()
		c.Next()
		finished = true
	}
}
