package proxy

import (
	"testing"
	"time"
)

func TestModChannelWithoutBackendReturnsFailure(t *testing.T) {
	for _, leave := range []bool{false, true} {
		result := make(chan bool, 1)
		go func(leave bool) {
			cc := &ClientConn{}
			if leave {
				result <- <-cc.LeaveModChan("mod:chan")
			} else {
				result <- <-cc.JoinModChan("mod:chan")
			}
		}(leave)
		select {
		case ok := <-result:
			if ok {
				t.Fatal("modch join/leave succeeded without server conn")
			}
		case <-time.After(time.Second):
			t.Fatalf("modch join/leave timeout (1s), leave=%t", leave)
		}
	}
}
