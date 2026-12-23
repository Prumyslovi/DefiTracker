package helpdesk

import (
 "context"
 "errors"
 "testing"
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
