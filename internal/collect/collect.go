package collect

import "net/netip"

type Conn struct {
	Process string
	PID     int
	Dir     string
	Peer    netip.Addr
	Local   netip.Addr
	Port    uint16
}

type Collector interface {
	Collect() ([]Conn, error)
}
