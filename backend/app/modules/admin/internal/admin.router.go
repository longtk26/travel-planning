package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
)

type AdminRouter struct {
	presenter *AdminPresenter
}

func NewAdminRouter(presenter *AdminPresenter) *AdminRouter {
	return &AdminRouter{presenter: presenter}
}

func RegisterRoutes(router *gin.Engine, r *AdminRouter) { r.Register(router) }

// Register mounts the admin's reports. The group's RequireAdmin covers every route in it: add new ones here.
func (r *AdminRouter) Register(router *gin.Engine) {
	g := router.Group("api/v1/admin", noStore, middlewares.RequireAdmin())
	{
		g.GET("/overview", r.presenter.Overview)
		g.GET("/google", middlewares.ValidateQueryParams[dto.RangeQueryDto](), r.presenter.Google)
		g.GET("/users", middlewares.ValidateQueryParams[dto.UsersQueryDto](), r.presenter.Users)
		g.GET("/activity", middlewares.ValidateQueryParams[dto.RangeQueryDto](), r.presenter.Activity)
		g.GET("/system", middlewares.ValidateQueryParams[dto.RangeQueryDto](), r.presenter.System)
	}
}

func noStore(c *gin.Context) { c.Header("Cache-Control", "private, no-store") }
