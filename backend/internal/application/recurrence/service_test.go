package recurrence

import (
	"testing"
	"time"
)

func TestNextDueDate(t *testing.T){
	date:=time.Date(2026,12,14,0,0,0,0,time.UTC)
	cases:=[]struct{unit string;value int;want string}{{"day",1,"2026-12-15"},{"week",2,"2026-12-28"},{"month",1,"2027-01-14"},{"year",1,"2027-12-14"}}
	for _,c:=range cases{got:=nextDue(date,c.value,c.unit).Format("2006-01-02");if got!=c.want{t.Fatalf("%s: got %s want %s",c.unit,got,c.want)}}
}


func TestNextDueDateClampsMonthEnd(t *testing.T) {
	cases := []struct{ date, unit, want string; value int }{
		{"2026-01-31", "month", "2026-02-28", 1},
		{"2024-01-31", "month", "2024-02-29", 1},
		{"2024-02-29", "year", "2025-02-28", 1},
		{"2026-03-31", "month", "2026-02-28", -1},
		{"2026-02-28", "month", "2026-03-31", 1},
	}
	for _, tc := range cases {
		date, err := time.Parse("2006-01-02", tc.date)
		if err != nil { t.Fatal(err) }
		got := NextDueDate(date, tc.value, tc.unit).Format("2006-01-02")
		if got != tc.want { t.Errorf("%s + %d %s: got %s, want %s", tc.date, tc.value, tc.unit, got, tc.want) }
	}
}
