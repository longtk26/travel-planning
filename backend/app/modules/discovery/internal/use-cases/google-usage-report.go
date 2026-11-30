package usecases

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
)

const (
	googleCallsKept     = 90 * 24 * time.Hour
	googleFailureWindow = 7 * 24 * time.Hour
	googleFailuresShown = 20
)

// GoogleUsageReport shows this billing month's Google calls per SKU against the configured limits.
func (uc *DiscoveryUseCases) GoogleUsageReport(ctx context.Context) (dto.GoogleUsageReportDto, error) {
	now := uc.now()
	day := rules.GoogleBillingDay(now)
	usage, err := uc.usage.MonthUsage(ctx, day)
	if err != nil {
		return dto.GoogleUsageReportDto{}, err
	}

	bySKU := map[string]dto.GoogleSKUUsageDto{}
	budgets := map[string]*dto.GoogleDailyBudgetDto{}
	family := func(sku string) *dto.GoogleDailyBudgetDto {
		f := skuFamily(sku)
		if budgets[f] == nil {
			budgets[f] = &dto.GoogleDailyBudgetDto{Family: f, Budget: uc.googleLimits(discoveryout.SKU(sku)).DailyCallBudget}
		}
		return budgets[f]
	}
	for sku := range uc.settings.MonthlyCaps {
		bySKU[string(sku)] = dto.GoogleSKUUsageDto{SKU: string(sku)}
		family(string(sku))
	}
	for _, u := range usage {
		bySKU[u.SKU] = dto.GoogleSKUUsageDto{
			SKU: u.SKU, MonthCalls: u.MonthCalls, TodayCalls: u.DayCalls, MonthRefused: u.MonthRefused, TodayRefused: u.DayRefused,
		}
		family(u.SKU).Calls += u.DayCalls
	}

	report := dto.GoogleUsageReportDto{
		BillingMonth: day.Format("2006-01"), BillingDay: day.Format("2006-01-02"),
		DayResetsAt: rules.NextGoogleBillingDay(now), MonthResetsAt: rules.NextGoogleBillingMonth(now),
		Enabled: uc.google.Enabled(),
	}
	for _, row := range bySKU {
		row.MonthlyCap = uc.settings.MonthlyCaps[discoveryout.SKU(row.SKU)]
		if row.MonthlyCap > 0 {
			remaining := max(row.MonthlyCap-row.MonthCalls, 0)
			row.Remaining = &remaining
		}
		b := family(row.SKU)
		switch {
		case row.MonthlyCap > 0 && row.MonthCalls >= row.MonthlyCap:
			row.BlockedBy = "monthly"
		case b.Budget > 0 && b.Calls >= b.Budget:
			row.BlockedBy = "daily"
		}
		report.SKUs = append(report.SKUs, row)
	}
	slices.SortFunc(report.SKUs, func(a, b dto.GoogleSKUUsageDto) int { return strings.Compare(a.SKU, b.SKU) })
	for _, b := range budgets {
		report.DailyBudgets = append(report.DailyBudgets, *b)
	}
	slices.SortFunc(report.DailyBudgets, func(a, b dto.GoogleDailyBudgetDto) int { return strings.Compare(b.Family, a.Family) })
	return report, nil
}

// GoogleActivity is the history of the last days (billing days), what this month's calls were for, and what failed.
func (uc *DiscoveryUseCases) GoogleActivity(ctx context.Context, days int) (dto.GoogleActivityDto, error) {
	now := uc.now()
	day := rules.GoogleBillingDay(now)
	out := dto.GoogleActivityDto{History: []dto.GoogleDayDto{}, Purposes: []dto.GoogleCallGroupDto{}, Failures: []dto.GoogleFailureDto{}}
	history, err := uc.usage.History(ctx, day.AddDate(0, 0, 1-days), day)
	if err != nil {
		return out, err
	}
	for _, h := range history {
		out.History = append(out.History, dto.GoogleDayDto(h))
	}
	groups, err := uc.usage.CallGroups(ctx, time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location()))
	if err != nil {
		return out, err
	}
	for _, g := range groups {
		out.Purposes = append(out.Purposes, dto.GoogleCallGroupDto(g))
	}
	failures, err := uc.usage.Failures(ctx, now.Add(-googleFailureWindow), googleFailuresShown)
	if err != nil {
		return out, err
	}
	for _, f := range failures {
		out.Failures = append(out.Failures, dto.GoogleFailureDto(f))
	}
	return out, nil
}

// PurgeGoogleCalls deletes call logs past their retention; the daily counters are kept.
func (uc *DiscoveryUseCases) PurgeGoogleCalls(ctx context.Context) error {
	return uc.usage.PurgeCalls(ctx, uc.now().Add(-googleCallsKept))
}
