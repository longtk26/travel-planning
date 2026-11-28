package usecases

import (
	"context"
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
)

// GoogleUsageReport shows this billing month's Google calls per SKU against the configured caps.
func (uc *DiscoveryUseCases) GoogleUsageReport(ctx context.Context) (dto.GoogleUsageReportDto, error) {
	day := rules.GoogleBillingDay(uc.now())
	usage, err := uc.usage.MonthUsage(ctx, day)
	if err != nil {
		return dto.GoogleUsageReportDto{}, err
	}

	bySKU := map[string]dto.GoogleSKUUsageDto{}
	for sku := range uc.settings.MonthlyCaps {
		bySKU[string(sku)] = dto.GoogleSKUUsageDto{SKU: string(sku)}
	}
	report := dto.GoogleUsageReportDto{
		BillingMonth:    day.Format("2006-01"),
		BillingDay:      day.Format("2006-01-02"),
		DailyCallBudget: uc.settings.DailyCallBudget,
	}
	for _, u := range usage {
		row := bySKU[u.SKU]
		row.SKU, row.MonthCalls, row.TodayCalls = u.SKU, u.MonthCalls, u.DayCalls
		bySKU[u.SKU] = row
		report.TodayCalls += u.DayCalls
	}

	for _, row := range bySKU {
		row.MonthlyCap = uc.settings.MonthlyCaps[discoveryout.SKU(row.SKU)]
		if row.MonthlyCap > 0 {
			remaining := max(row.MonthlyCap-row.MonthCalls, 0)
			row.Remaining = &remaining
		}
		report.SKUs = append(report.SKUs, row)
	}
	slices.SortFunc(report.SKUs, func(a, b dto.GoogleSKUUsageDto) int { return strings.Compare(a.SKU, b.SKU) })
	return report, nil
}
