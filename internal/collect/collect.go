package collect

import "net/netip"

type Conn struct {
	Process string
	PID     int
	Dir     string // "in" или "out"
	Peer    netip.Addr
	Port    uint16 // для in локальный порт, для out удалённый
}

type Collector interface {
	Collect() ([]Conn, error)
}
