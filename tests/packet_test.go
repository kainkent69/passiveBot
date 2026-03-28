package tests

import (
	"testing"
	"time"

	"github.com/kainkent69/passiveBot/src/packet"
)

func TestPacket(t *testing.T) {
	t.Run("init", func(t *testing.T) {
		// figure where the  source should come from
		packet.InitMaster(20, 100000, 70000, 7000)
	})
	t.Run("request", func(t *testing.T) {
		t.Run("successful funding", func(t *testing.T) {
			const AMOUNT = 10000
			packet.Request(AMOUNT, time.Second*3)
		})
		t.Run("too late", func(t *testing.T) {})
	})
}
