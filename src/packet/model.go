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
	Id           int
	isRequesting bool
	master       *Master
}

type Funding struct {
	Amount   int64
	Error    error
	Random   bool
	Approved bool
	Expired  bool
}

func (m *Master) getRandom() *Packet {
	slog.Info("packet: getting random packet")
	count := len(m.Children)
	slog.Debug("", "count", count)
	rand := rand.IntN(count)
	return m.Children[rand]
}

// request for funding
// please unlock the packet after use
func (m *Master) Fund(amount int64, ctx context.Context) (Funding, *Packet) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var p = m.Try()
	f := Funding{
		Amount: amount,
	}
	fchan := make(chan bool, 1)
	if p == nil {
		slog.Debug("has not found a packet ")
		p = m.getRandom()
		f.Random = true
		slog.Debug("found random packet", "id", p.Id)
	}

	// use goroutine
	go func() {

		if ctx.Err() != nil {
			slog.Error("already  cleaned")
			f.Expired = true
			fchan <- false
		}

		if f.Random {
			p.Lock()
		}
		if p.Balance <= 5 && !p.isRequesting {
			slog.Error("small balance now ")
			go p.Replinish()
		}
		if p.Balance >= amount {
			slog.Debug("successful funding", "balance", p.Balance, "amount", amount)
			fchan <- true
		} else {
			fchan <- false
			slog.Debug("not enough balance", "balance", p.Balance, "amount", amount)
		}

		select {
		case <-ctx.Done():
			p.Unlock()
			return
		default:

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
func (m *Master) Try() *Packet {
	slog.Info("packet: try...")
	counter := m.counter
	for range 5 {
		rand := rand.IntN(counter)
		packet := m.Children[rand]
		if try := packet.TryLock(); try {
			slog.Info("packet: found not-lock packet")
			return packet
		}
	}
	slog.Debug("no packet found all busy")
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
	slog.Debug("request replisnishing", "id", p.Id)
	p.isRequesting = true
	defer func() {
		p.isRequesting = false
	}()
	slog.Info("packet: request to replinish data")
	p.master.Lock()
	p.Lock()
	defer p.Unlock()
	if p.master.Balance < p.master.Grant {
		slog.Debug("packet: replinishing from low balance")
		if p.master.Balance > 0 {
			slog.Debug("packet: drain balance")
			p.Balance += p.master.Balance
			p.master.Balance = 0
			return
		}
		slog.Debug("packet: has not replisnished")
	} else {
		slog.Debug("packet: replinished normally...")
		grant := p.master.Grant
		p.Balance += grant
		p.master.Balance -= grant
		return
	}
}

// do are quest
func (m *Master) Request(amount int64, time time.Duration) Funding {
	ctx, cancel := context.WithTimeout(context.Background(), time)
	defer cancel()
	funds, p := m.Fund(amount, ctx)
	if funds.Approved {
		p.Balance -= amount
	}
	if p != nil {
		slog.Debug("there is a packet")
		p.Unlock()
	}

	return funds
}
