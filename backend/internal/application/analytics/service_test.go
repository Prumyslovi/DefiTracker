package analytics

import (
	"context"
	"testing"
	"time"
)

type fakeRepository struct{ from,to time.Time; admin bool; assignedTo string }
func(f *fakeRepository)Dashboard(_ context.Context,_ string,admin bool,assignedTo string,from,to time.Time)(*Dashboard,error){
	f.from,f.to,f.admin,f.assignedTo=from,to,admin,assignedTo
	return &Dashboard{From:from,To:to},nil
}

func TestDashboardPassesPeriodAndAccessScope(t *testing.T){
	repo:=&fakeRepository{}
	from:=time.Date(2026,12,1,0,0,0,0,time.UTC)
	to:=time.Date(2026,12,31,0,0,0,0,time.UTC)
	result,err:=NewService(repo).Dashboard(context.Background(),"user-id","user",from,to,"")
	if err!=nil{t.Fatal(err)}
	loc, _ := time.LoadLocation("Europe/Moscow")
	if repo.from.In(loc).Format("2006-01-02") != "2026-12-01" ||
		repo.to.In(loc).Format("2006-01-02") != "2026-12-31" || repo.admin {
		t.Fatal("period or access scope is incorrect")
	}
	if result.From.In(loc).Format("2006-01-02") != "2026-12-01" {
		t.Fatal("period is missing")
	}
}
func TestDashboardRejectsInvalidPeriod(t *testing.T){
	_,err:=NewService(&fakeRepository{}).Dashboard(context.Background(),"user-id","user",
		time.Date(2024,1,1,0,0,0,0,time.UTC),time.Date(2026,1,2,0,0,0,0,time.UTC),"")
	if err!=ErrInvalidPeriod{t.Fatalf("expected ErrInvalidPeriod, got %v",err)}
}

func TestDashboardRejectsInvalidEmployeeFilter(t *testing.T) {
	_, err := NewService(&fakeRepository{}).Dashboard(context.Background(), "user-id", "user", time.Time{}, time.Time{}, "not-a-uuid")
	if err != ErrInvalidFilter { t.Fatalf("expected ErrInvalidFilter, got %v", err) }
}
