package helpdesk

import (
 "context"
 "errors"
 "testing"
 "strings"
 "time"
)

const testActor="00000000-0000-0000-0000-000000000001"
const testRequest="00000000-0000-0000-0000-000000000002"

func TestSubmitRejectsMissingTitle(t *testing.T) {
 service:=NewService(nil)
 _,err:=service.Submit(context.Background(),string(make([]byte,64)),SubmitInput{Description:"Description",Impact:"convenience"})
 if !errors.Is(err,ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v",err) }
}

func TestRejectedStatusRequiresReason(t *testing.T) {
 service:=NewService(nil)
 _,err:=service.UpdateStatus(context.Background(),testRequest,testActor,StatusInput{Status:"rejected"})
 if !errors.Is(err,ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v",err) }
}

func TestDeferredStatusRequiresFutureDate(t *testing.T) {
 service:=NewService(nil)
 _,err:=service.UpdateStatus(context.Background(),testRequest,testActor,StatusInput{Status:"deferred"})
 if !errors.Is(err,ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v",err) }
}

func TestSubmitRejectsUnknownImpact(t *testing.T) {
 service:=NewService(nil)
 _,err:=service.Submit(context.Background(),strings.Repeat("a",64),SubmitInput{Title:"Title",Description:"Description",Impact:"wishlist"})
 if !errors.Is(err,ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput for legacy impact, got %v",err) }
}



type statusRecordingRepository struct {
 Repository
 called bool
 input StatusInput
}
func(r *statusRecordingRepository)UpdateStatus(_ context.Context,id,actor string,in StatusInput)(*Request,error){
 r.called=true;r.input=in
 return &Request{ID:id,Status:in.Status},nil
}
func TestAcceptedStatusCanBeSetBeforeTaskLink(t *testing.T){
 repo:=&statusRecordingRepository{}
 service:=NewService(repo)
 q,err:=service.UpdateStatus(context.Background(),testRequest,testActor,StatusInput{Status:"accepted"})
 if err!=nil{t.Fatalf("accepting without linked tasks should be allowed: %v",err)}
 if !repo.called||q==nil||q.Status!="accepted"{t.Fatalf("expected accepted status to reach repository, got %#v",q)}
}

func TestAcceptedRequestCanBeDeferred(t *testing.T){
 repo:=&statusRecordingRepository{}
 service:=NewService(repo)
 due:=time.Now().Add(24*time.Hour)
 q,err:=service.UpdateStatus(context.Background(),testRequest,testActor,StatusInput{Status:"deferred",DeferredUntil:&due})
 if err!=nil{t.Fatalf("deferring an accepted request should be allowed: %v",err)}
 if !repo.called||q==nil||q.Status!="deferred"{t.Fatalf("expected deferred status to reach repository, got %#v",q)}
}
