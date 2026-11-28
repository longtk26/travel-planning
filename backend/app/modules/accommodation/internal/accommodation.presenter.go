package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	usecases "github.com/longtk26/travel-planning/backend/app/modules/accommodation/internal/use-cases"
	"github.com/longtk26/travel-planning/backend/pkg"
)

type AccommodationPresenter struct {
	uc usecases.IAccommodationUseCases
}

func NewAccommodationPresenter(uc usecases.IAccommodationUseCases) *AccommodationPresenter {
	return &AccommodationPresenter{uc: uc}
}

func (p *AccommodationPresenter) GetDestinationStays(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.StayQueryDto](c)
	data, err := p.uc.GetDestinationStays(c.Request.Context(), c.Param("slug"), query)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.JSON(http.StatusOK, data)
}

// Book records the click and redirects to the booking channel (E4-S4).
func (p *AccommodationPresenter) Book(c *gin.Context) {
	query, _ := pkg.GetQuery[dto.BookQueryDto](c)
	link, err := p.uc.BookingRedirect(c.Request.Context(), c.Param("id"), query)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Redirect(http.StatusFound, link)
}
