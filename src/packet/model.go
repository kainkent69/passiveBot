package packet

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"
)

type Packet struct {
	Balance int64
	sync.RWMutex
	Id int
}

type Funding struct {
	Amount   int64
	Error    error
	Random   bool
	Approved bool
	Expired  bool
}

func getRandom() *Packet {
	slog.Info("packet: getting random packet")
	count := MasterPacket.count
	rand := rand.IntN(count)
	return MasterPacket.Children[rand]
}

// request for funding
// please unlock the packet after use
func funding(amount int64, ctx context.Context) (Funding, *Packet) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var p = Try()
	f := Funding{
		Amount: amount,
	}
	if p == nil {
		slog.Debug("has not found a packet ")
		p = getRandom()
		f.Random = true
		p.Lock()
		slog.Debug("found random packet", "id", p.Id)
	}

	fchan := make(chan bool, 1)
	// use goroutine
	go func() {
		if ctx.Err() != nil {
			slog.Error("already  cleaned")
			fchan <- false
		}
		if p.Balance <= 5 {
			slog.Error("small balance now ")
			go p.Replinish()
		}
		if p.Balance >= amount {
			fchan <- true
		} else {
			fchan <- false
		}

	}()

	select {
	case res := <-fchan:
		f.Approved = res
		if res {
			return f, p
		}
		p.Unlock()
		return f, nil
	case <-ctx.Done():
		p.Unlock()
		f.Expired = true
		return f, nil
	}
}

type Master struct {
	Packet
	Children []*Packet
	counter  int
	// granting (packet requesting balance)
	ToGrant int64
	Grant   int64
	// settings
	count int
}

func (m *Master) PacketCount() int {
	return m.counter
}

// try getting a free  packet
func Try() *Packet {
	slog.Info("packet: try...")
	counter := MasterPacket.counter
	rand := rand.IntN(counter)
	for range 5 {
		packet := MasterPacket.Children[rand]
		if try := packet.TryLock(); try {
			slog.Info("packet: found not-lock packet")
			return packet
		}
	}
	slog.Debug("no packet found")
	return nil
}

// request for a balance

// the interface of an algorithim should have
type Roller interface {
	// the method for calling result
	Roll(data any) Result
	// the porbability to yeild result
	Prob() int64
	// has multiplier
	HasM() bool
}

// for the initor
type Initor[T any] interface {
	Init(data T)
}

// the spinner for many games
type Spinner interface {
	Spin(data any) Result
}

// the result of every data
type Result struct {
	// data for any algorithim that is a roller
	Data any `json:"data"`
	// the multiplier basically 1 most of the time
	M int
	// the base reward without the multiplier
	B float64 `json:"base"`
	// the total reward
	T float64 `json:"reward"`
	// if they hit
	Hit bool `json:"hit"`
	// forced lose
	IsF bool
}

type name = string
type NamedAlgoMap map[name]Roller

// the requester
type Requestor interface {
	Request(amount float64) bool
}

type Requester struct {
	sig    chan bool
	ctx    context.Context
	cancel context.CancelFunc
}

// get the packet some balance
func (p *Packet) Replinish() {
	slog.Info("packet: request to replinish data")
	MasterPacket.Lock()
	p.Lock()
	defer p.Unlock()
	if MasterPacket.Balance < MasterPacket.Grant {
		slog.Debug("packet: replinishing from low balance")
		if MasterPacket.Balance > 0 {
			slog.Debug("packet: drain balance")
			p.Balance += MasterPacket.Balance
			MasterPacket.Balance = 0
			return
		}
		slog.Debug("packet: has not replisnished")
	} else {
		slog.Debug("packet: replinished normally...")
		grant := MasterPacket.Grant
		p.Balance += grant
		MasterPacket.Balance -= grant
		return
	}
}

// do are quest
func Request(amount int64, time time.Duration) Funding {
	ctx, cancel := context.WithTimeout(context.Background(), time)
	defer cancel()
	funds, p := funding(amount, ctx)
	if funds.Approved {
		p.Balance -= amount
	}
	if p != nil {
		slog.Debug("there is a packet")
		p.Unlock()
	}
	return funds
}
