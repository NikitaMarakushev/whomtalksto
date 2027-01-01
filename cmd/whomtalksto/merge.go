package main

import (
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strings"

	"whomtalksto/internal/store"
)

// merge принимает аргументы вида name:ip[,ip]=file.db
func merge(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: merge name:ip[,ip]=file.db ...")
	}
	hosts := map[string]string{} // IP -> имя хоста
	data := map[string][]store.Record{}

	for _, arg := range args {
		spec, path, ok := strings.Cut(arg, "=")
		name, ips, ok2 := strings.Cut(spec, ":")
		if !ok || !ok2 {
			return fmt.Errorf("bad argument %q", arg)
		}
		for _, ip := range strings.Split(ips, ",") {
			addr, err := netip.ParseAddr(ip)
			if err != nil {
				return err
			}
			hosts[addr.String()] = name
		}
		if _, err := os.Stat(path); err != nil {
			return err
		}
		s, err := store.Open(path)
		if err != nil {
			return err
		}
		records, err := s.List()
		s.Close()
		if err != nil {
			return err
		}
		data[name] = records
	}

	mermaid(edges(hosts, data))
	return nil
}

func edges(hosts map[string]string, data map[string][]store.Record) []store.Record {
	listeners := map[string]string{} // "host:port" -> процесс
	outgoing := map[string]bool{}    // "from>to:port"
	for host, records := range data {
		for _, r := range records {
			key := fmt.Sprintf("%s:%d", host, r.Port)
			if r.Dir == "in" {
				listeners[key] = r.Process
			} else if peer, ok := hosts[r.Peer]; ok {
				outgoing[fmt.Sprintf("%s>%s:%d", host, peer, r.Port)] = true
			}
		}
	}

	unique := map[store.Record]bool{}
	for host, records := range data {
		for _, r := range records {
			if addr, err := netip.ParseAddr(r.Peer); err == nil && addr.IsLoopback() {
				continue
			}
			peer, known := hosts[r.Peer]
			if !known {
				peer = r.Peer
			}
			// это соединение уже видно со стороны клиента
			if r.Dir == "in" && known && outgoing[fmt.Sprintf("%s>%s:%d", peer, host, r.Port)] {
				continue
			}
			if r.Dir == "out" && known {
				if p, ok := listeners[fmt.Sprintf("%s:%d", peer, r.Port)]; ok {
					peer += "/" + p
				}
			}
			unique[store.Record{Process: host + "/" + r.Process, Dir: r.Dir, Peer: peer, Port: r.Port}] = true
		}
	}

	out := make([]store.Record, 0, len(unique))
	for r := range unique {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]) < fmt.Sprint(out[j]) })
	return out
}
