package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/dto"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/transport/internal/use-cases"
	"github.com/longtk26/travel-planning/backend/pkg"
)

type TransportPresenter struct {
	uc usecases.ITransportUseCases
}

func NewTransportPresenter(uc usecases.ITransportUseCases) *TransportPresenter {
	return &TransportPresenter{uc: uc}
}

func (p *TransportPresenter) GetGuide(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.GuideQueryDto](c)
	data, err := p.uc.GetGuide(c.Request.Context(), c.Param("slug"), query.Origin, query.Lang)
	if err != nil {
		_ = c.Error(err)
		return
	}
	// Curated data changes rarely; Google content inside is at most 30 days old anyway.
	c.Header("Cache-Control", "public, max-age=300")
	c.JSON(http.StatusOK, data)
}
