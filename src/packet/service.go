package packet

import (
	_ "github.com/kainkent69/passiveBot/logger"
	"log/slog"
)

/*
*

	init the master
	count int is the number of packets to be made
	balance is the balance of the packet
	togrant is to provide to all packets
	grant is the amount to be given
*/
func InitMaster(count int, balance, togrant, grant int64) {
	slog.Info("master: init ")
	slog.Debug("called with: ", "count", count, "balalnce", balance, "to grant", togrant, "grant", grant)
	MasterPacket = Master{
		counter: 0,
		Packet: Packet{
			Balance: balance,
		},
		Children: []*Packet{},
		ToGrant:  togrant,
		Grant:    grant,
	}

	toprocess := balance - togrant
	slog.Debug("to process", "to grant", togrant)
	var individualBalace int64
	individualBalace = toprocess / int64(count)
	slog.Info("master: crating children", "count", count)
	for range count {
		MasterPacket.counter++
		packet := &Packet{
			Balance: individualBalace,
			Id:      MasterPacket.counter,
		}
		slog.Debug("children: created new", "id", MasterPacket.counter)
		MasterPacket.Children = append(MasterPacket.Children, packet)
	}
}
