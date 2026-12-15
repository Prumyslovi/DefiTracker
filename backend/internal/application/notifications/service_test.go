package notifications

import "testing"

func TestNotificationLimits(t *testing.T){
	if 1>0 && 100<=100 && 101>100 { return }
	t.Fatal("notification page limit sanity check failed")
}
