package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
)

const utf8BOM = "\xef\xbb\xbf" // spreadsheet apps often prepend it to CSV exports

// Curated place CSV columns. Tags are separated by "|". Only category and tags are mandatory
// columns; each row needs a name, google_place_id or query.
var placeColumns = []string{
	"name", "google_place_id", "query", "category", "tags", "suggested_duration_min", "best_time_of_day",
	"ticket_price_vnd", "avg_spend_vnd", "area", "address", "editorial_note_vi", "editorial_note_en", "editorial_boost",
}

func readPlaceCSV(path string) ([]dto.PlaceImportRowDto, []dto.RowErrorDto, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	return parsePlaceCSV(f)
}

func parsePlaceCSV(r io.Reader) ([]dto.PlaceImportRowDto, []dto.RowErrorDto, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read header: %w", err)
	}
	index := map[string]int{}
	for i, col := range header {
		index[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(col, utf8BOM)))] = i
	}
	for _, required := range []string{"category", "tags"} {
		if _, ok := index[required]; !ok {
			return nil, nil, fmt.Errorf("missing required column %q (columns: %s)", required, strings.Join(placeColumns, ","))
		}
	}

	var rows []dto.PlaceImportRowDto
	var rowErrors []dto.RowErrorDto
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		line, _ := reader.FieldPos(0)
		get := func(col string) string {
			i, ok := index[col]
			if !ok || i >= len(record) {
				return ""
			}
			return strings.TrimSpace(record[i])
		}
		if strings.TrimSpace(strings.Join(record, "")) == "" {
			continue
		}

		row := dto.PlaceImportRowDto{
			Line:            line,
			Name:            get("name"),
			GooglePlaceID:   get("google_place_id"),
			Query:           get("query"),
			Category:        get("category"),
			Tags:            strings.Split(get("tags"), "|"),
			BestTimeOfDay:   get("best_time_of_day"),
			Area:            get("area"),
			Address:         get("address"),
			EditorialNoteVi: get("editorial_note_vi"),
			EditorialNoteEn: get("editorial_note_en"),
		}
		var errs []error
		parseInt := func(col string) *int64 {
			s := get(col)
			if s == "" {
				return nil
			}
			v, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %q is not an integer", col, s))
				return nil
			}
			return &v
		}
		row.TicketPriceVnd = parseInt("ticket_price_vnd")
		row.AvgSpendVnd = parseInt("avg_spend_vnd")
		if v := parseInt("suggested_duration_min"); v != nil {
			minutes := int(*v)
			row.SuggestedDurationMin = &minutes
		}
		if v := parseInt("editorial_boost"); v != nil {
			row.EditorialBoost = int(*v)
		}
		if len(errs) > 0 {
			rowErrors = append(rowErrors, dto.RowErrorDto{Line: line, Message: errors.Join(errs...).Error()})
			continue
		}
		rows = append(rows, row)
	}
	return rows, rowErrors, nil
}
