package collect

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Proc struct{ Root string }

type owner struct {
	pid  int
	name string
}

func (p Proc) Collect() ([]Conn, error) {
	owners := p.owners()
	seen := map[string]bool{}
	var out []Conn

	dirs, err := filepath.Glob(filepath.Join(p.Root, "[0-9]*"))
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		ns, err := os.Readlink(filepath.Join(dir, "ns", "net"))
		if err != nil || seen[ns] {
			continue
		}
		socks, err := readSockets(filepath.Join(dir, "net"))
		if err != nil {
			continue
		}
		seen[ns] = true

		out = append(out, connections(socks, owners)...)
	}
	if len(seen) == 0 {
		return nil, errors.New("no readable network namespaces")
	}
	return out, nil
}

func readSockets(dir string) ([]socket, error) {
	var socks []socket
	for _, name := range []string{"tcp", "tcp6"} {
		f, err := os.Open(filepath.Join(dir, name))
		if name == "tcp6" && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		s, err := parseTCP(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		socks = append(socks, s...)
	}
	return socks, nil
}

func connections(socks []socket, owners map[uint64]owner) []Conn {
	listening := map[uint16]bool{}
	for _, s := range socks {
		if s.State == stateListen {
			listening[s.Local.Port()] = true
		}
	}
	var out []Conn
	for _, s := range socks {
		if s.State != stateEstablished {
			continue
		}
		o, ok := owners[s.Inode]
		if !ok {
			o.name = "?"
		}
		c := Conn{Process: o.name, PID: o.pid, Dir: "out", Local: s.Local.Addr(), Peer: s.Remote.Addr(), Port: s.Remote.Port()}
		if listening[s.Local.Port()] {
			c.Dir, c.Port = "in", s.Local.Port()
		}
		out = append(out, c)
	}
	return out
}

// owners сопоставляет inode сокета и процесс.
func (p Proc) owners() map[uint64]owner {
	res := map[uint64]owner{}
	fds, _ := filepath.Glob(filepath.Join(p.Root, "[0-9]*", "fd", "*"))
	for _, fd := range fds {
		link, err := os.Readlink(fd)
		if err != nil || !strings.HasPrefix(link, "socket:[") {
			continue
		}
		inode, err := strconv.ParseUint(strings.Trim(link[len("socket:"):], "[]"), 10, 64)
		if err != nil {
			continue
		}
		dir := filepath.Dir(filepath.Dir(fd))
		pid, _ := strconv.Atoi(filepath.Base(dir))
		comm, _ := os.ReadFile(filepath.Join(dir, "comm"))
		res[inode] = owner{pid, strings.TrimSpace(string(comm))}
	}
	return res
}
