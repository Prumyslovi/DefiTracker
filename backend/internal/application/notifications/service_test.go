package notifications

import (
	"context"
	"testing"
)

type fakeRepository struct{ filter Filter; markedAll bool }
func (f *fakeRepository) List(_ context.Context,_ string,filter Filter)(*Page,error){f.filter=filter;return &Page{},nil}
func (f *fakeRepository) MarkRead(context.Context,string,string)error{return nil}
func (f *fakeRepository) MarkAllRead(context.Context,string)(int64,error){f.markedAll=true;return 3,nil}
func (f *fakeRepository) GenerateDeadlineReminders(context.Context)(int64,error){return 0,nil}

func TestListDefaultLimit(t *testing.T){
	repo:=&fakeRepository{}
	if _,err:=NewService(repo).List(context.Background(),"user-id",Filter{});err!=nil{t.Fatal(err)}
	if repo.filter.Limit!=50{t.Fatalf("expected 50, got %d",repo.filter.Limit)}
}
func TestListRejectsLargeLimit(t *testing.T){
	repo:=&fakeRepository{}
	if _,err:=NewService(repo).List(context.Background(),"user-id",Filter{Limit:101});err!=ErrInvalidInput{t.Fatalf("expected ErrInvalidInput, got %v",err)}
	if repo.filter.Limit!=0{t.Fatal("repository called for invalid pagination")}
}
func TestMarkAllRead(t *testing.T){
	repo:=&fakeRepository{}
	count,err:=NewService(repo).MarkAllRead(context.Background(),"user-id")
	if err!=nil||count!=3||!repo.markedAll{t.Fatalf("unexpected mark-all result: %d %v",count,err)}
}
