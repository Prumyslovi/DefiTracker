package helpdesk

import (
 "context"
 "errors"
 "testing"
 "strings"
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

func TestSubmitAcceptsDefinedImpacts(t *testing.T) {
 impacts:=[]string{"financial_risk","work_blocked","regulatory","time_optimization","work_convenience"}
 for _,impact:=range impacts {
  service:=NewService(nil)
  _,err:=service.Submit(context.Background(),strings.Repeat("a",64),SubmitInput{Title:"Title",Description:"Description",Impact:impact})
  if errors.Is(err,ErrInvalidInput) { t.Errorf("impact %q should be accepted",impact) }
 }
}
