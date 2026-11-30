package dto

import (
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/admin/domain/rules"
	discoverydto "github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

type RangeQueryDto struct {
	Days int `form:"days" binding:"omitempty,oneof=7 30 90"` // default 30
}

type UsersQueryDto struct {
	Q        string `form:"q" binding:"omitempty,max=100"`
	Sort     string `form:"sort" binding:"omitempty,oneof=last_seen created trips google"`
	Days     int    `form:"days" binding:"omitempty,oneof=7 30 90"`
	Page     int    `form:"page" binding:"omitempty,min=1,max=10000"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100"`
}

type OverviewDto struct {
	Alerts      []rules.Alert                     `json:"alerts"`
	Users       entity.UserStats                  `json:"users"`
	Google      discoverydto.GoogleUsageReportDto `json:"google"`
	Trips7d     int                               `json:"trips_7d"`
	Requests24h int                               `json:"requests_24h"`
	Errors24h   int                               `json:"server_errors_24h"`
	Queue       entity.RequestQueue               `json:"queue"`
	CheckedAt   time.Time                         `json:"checked_at"`
}

type GoogleDto struct {
	Report discoverydto.GoogleUsageReportDto `json:"report"`
	discoverydto.GoogleActivityDto
	Users []entity.GoogleUser `json:"users"` // who caused calls this billing month
}

type UsersDto struct {
	Stats       entity.UserStats  `json:"stats"`
	NewByDay    []entity.DayCount `json:"new_by_day"`
	ActiveByDay []entity.DayCount `json:"active_by_day"`
	Items       []entity.UserRow  `json:"items"`
	Total       int               `json:"total"`
	Page        int               `json:"page"`
	PageSize    int               `json:"page_size"`
}

type ActivityDto struct {
	Trips        entity.TripStats         `json:"trips"`
	TripsByDay   []entity.DayCount        `json:"trips_by_day"`
	Generations  []entity.GenerationGroup `json:"generations"`
	Destinations []entity.DestinationRank `json:"destinations"`
	Clicks       []entity.NamedCount      `json:"clicks"`
	Queue        entity.RequestQueue      `json:"queue"`
}

type SystemDto struct {
	Traffic   []entity.TrafficDay `json:"traffic"`
	Routes    []entity.RouteStats `json:"routes"`
	Data      entity.DataHealth   `json:"data"`
	Queue     entity.RequestQueue `json:"queue"`
	StartedAt time.Time           `json:"started_at"` // this API process
}
