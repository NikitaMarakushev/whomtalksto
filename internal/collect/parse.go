package collect

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/netip"
	"strconv"
	"strings"
)

const (
	stateEstablished = 0x01
	stateListen      = 0x0A
)

type socket struct {
	Local, Remote netip.AddrPort
	State         uint8
	Inode         uint64
}

func parseTCP(r io.Reader) ([]socket, error) {
	sc := bufio.NewScanner(r)
	sc.Scan() // заголовок
	var out []socket
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 10 {
			return nil, fmt.Errorf("short line: %q", sc.Text())
		}
		local, err := parseAddr(f[1])
		if err != nil {
			return nil, err
		}
		remote, err := parseAddr(f[2])
		if err != nil {
			return nil, err
		}
		state, err := strconv.ParseUint(f[3], 16, 8)
		if err != nil {
			return nil, fmt.Errorf("state: %w", err)
		}
		inode, err := strconv.ParseUint(f[9], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("inode: %w", err)
		}
		out = append(out, socket{local, remote, uint8(state), inode})
	}
	return out, sc.Err()
}

// parseAddr разбирает "0100007F:1F90" (little-endian хост).
func parseAddr(s string) (netip.AddrPort, error) {
	var zero netip.AddrPort
	host, port, ok := strings.Cut(s, ":")
	if !ok {
		return zero, fmt.Errorf("bad address %q", s)
	}
	b, err := hex.DecodeString(host)
	if err != nil || (len(b) != 4 && len(b) != 16) {
		return zero, fmt.Errorf("bad host %q", host)
	}
	for i := 0; i < len(b); i += 4 {
		binary.BigEndian.PutUint32(b[i:], binary.LittleEndian.Uint32(b[i:]))
	}
	p, err := strconv.ParseUint(port, 16, 16)
	if err != nil {
		return zero, fmt.Errorf("bad port %q: %w", port, err)
	}
	addr, _ := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(addr.Unmap(), uint16(p)), nil
}
