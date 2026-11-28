package main

import (
	"strings"
	"testing"
)

func TestParsePlaceCSV(t *testing.T) {
	input := utf8BOM + `name,query,category,tags,suggested_duration_min,ticket_price_vnd,editorial_boost
Hồ Xuân Hương,"Hồ Xuân Hương, Đà Lạt",nature,walking|free,60,0,1
,Chợ Đà Lạt,market,local-food,abc,,

Bad boost,,cafe,view,,,x
`
	rows, rowErrors, err := parsePlaceCSV(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || len(rowErrors) != 2 {
		t.Fatalf("rows=%+v errors=%+v", rows, rowErrors)
	}

	r := rows[0]
	if r.Line != 2 || r.Name != "Hồ Xuân Hương" || r.Query != "Hồ Xuân Hương, Đà Lạt" || r.Category != "nature" {
		t.Fatalf("row = %+v", r)
	}
	if len(r.Tags) != 2 || *r.SuggestedDurationMin != 60 || *r.TicketPriceVnd != 0 || r.EditorialBoost != 1 {
		t.Fatalf("row = %+v", r)
	}
	if rowErrors[0].Line != 3 || !strings.Contains(rowErrors[0].Message, "suggested_duration_min") {
		t.Fatalf("errors = %+v", rowErrors)
	}
	if rowErrors[1].Line != 5 {
		t.Fatalf("blank lines must be skipped but line numbers kept: %+v", rowErrors)
	}
}

func TestParsePlaceCSVRequiresCategoryAndTags(t *testing.T) {
	if _, _, err := parsePlaceCSV(strings.NewReader("name,category\nX,cafe\n")); err == nil {
		t.Fatal("expected missing tags column error")
	}
}
