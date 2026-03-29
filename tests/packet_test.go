package tests

import (
	"context"
	"testing"
	"time"

	"github.com/kainkent69/passiveBot/src/packet"
	"github.com/stretchr/testify/assert"
)

func TestPacket(t *testing.T) {
	t.Run("request", func(t *testing.T) {
		t.Run("successful funding", func(t *testing.T) {
			m := packet.NewMaster(5, 1000000, 700000, 20000)
			const AMOUNT = 10000
			funding := m.Request(AMOUNT, time.Second*3)
			exp := packet.Funding{
				Amount:   AMOUNT,
				Error:    nil,
				Approved: true,
				Expired:  false,
				Random:   false,
			}
			assert.Equal(t, exp, funding)

		})

		t.Run("not approved", func(t *testing.T) {
			m := packet.NewMaster(2, 10000, 7000, 500)
			funding := m.Request(10000, time.Second*3)
			exp := packet.Funding{
				Amount:   10000,
				Approved: false,
			}
			assert.Equal(t, exp, funding, "should be equal")

		})
		t.Run("expired", func(t *testing.T) {
			m := packet.NewMaster(1, 1000000, 700000, 20000)
			const AMOUNT = 10000
			m.Fund(AMOUNT, context.Background())

			funding := m.Request(AMOUNT, time.Second*3)
			exp := packet.Funding{
				Amount:  AMOUNT,
				Error:   nil,
				Expired: true,
				Random:  true,
			}
			_ = funding
			_ = exp
			assert.Equal(t, exp, funding)

		})
	})

	t.Run("try", func(t *testing.T) {
		m := packet.NewMaster(1, 1000000, 700000, 20000)
		const AMOUNT = 10000
		try := m.Try()
		assert.NotNil(t, try, "should not be nil")
		try = m.Try()
		assert.Nil(t, try, "should  be nil")

	})
}
