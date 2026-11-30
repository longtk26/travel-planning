package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/middlewares"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/dto"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/admin/internal/use-cases"
	"github.com/longtk26/travel-planning/backend/pkg"
	"github.com/rs/zerolog"
)

type AdminPresenter struct {
	uc     usecases.IAdminUseCases
	logger zerolog.Logger
}

func NewAdminPresenter(uc usecases.IAdminUseCases, logger zerolog.Logger) *AdminPresenter {
	return &AdminPresenter{uc: uc, logger: logger}
}

func respond[T any](c *gin.Context, data T, err error) {
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, data)
}

func (p *AdminPresenter) Overview(c *gin.Context) {
	data, err := p.uc.Overview(c.Request.Context())
	respond(c, data, err)
}

func (p *AdminPresenter) Google(c *gin.Context) {
	q, _ := pkg.GetQuery[dto.RangeQueryDto](c)
	data, err := p.uc.Google(c.Request.Context(), q.Days)
	respond(c, data, err)
}

// Users shows personal data (names and emails): who looked is logged.
func (p *AdminPresenter) Users(c *gin.Context) {
	q, _ := pkg.GetQuery[dto.UsersQueryDto](c)
	user, _ := middlewares.CurrentUser(c) // RequireAdmin guarantees one
	p.logger.Info().Str("admin", user.UserID).Int("page", q.Page).Bool("searched", q.Q != "").Msg("Admin opened the user list")
	data, err := p.uc.Users(c.Request.Context(), q)
	respond(c, data, err)
}

func (p *AdminPresenter) Activity(c *gin.Context) {
	q, _ := pkg.GetQuery[dto.RangeQueryDto](c)
	data, err := p.uc.Activity(c.Request.Context(), q.Days)
	respond(c, data, err)
}

func (p *AdminPresenter) System(c *gin.Context) {
	q, _ := pkg.GetQuery[dto.RangeQueryDto](c)
	data, err := p.uc.System(c.Request.Context(), q.Days)
	respond(c, data, err)
}
