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
