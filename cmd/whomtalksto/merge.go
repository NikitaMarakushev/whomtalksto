package main

import (
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strings"

	"whomtalksto/internal/store"
)

func merge(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: merge name:ip[,ip]=file.db ...")
	}
	hosts := map[string]string{}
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
	listeners := map[string]string{}
	locals := map[string]string{}
	for host, records := range data {
		for _, r := range records {
			if r.Dir == "in" {
				listeners[fmt.Sprintf("%s:%d", host, r.Port)] = r.Process
			}
			if _, isHost := hosts[r.Local]; !isHost && r.Process != "?" {
				locals[host+"|"+r.Local] = r.Process
			}
		}
	}

	unique := map[store.Record]bool{}
	for host, records := range data {
		for _, r := range records {
			if addr, err := netip.ParseAddr(r.Peer); err == nil && addr.IsLoopback() {
				continue
			}
			self, peer := host+"/"+r.Process, r.Peer
			if name, ok := hosts[r.Peer]; ok {
				peer = name
				if p, ok := listeners[fmt.Sprintf("%s:%d", name, r.Port)]; ok && r.Dir == "out" {
					peer += "/" + p
				}
			} else if p, ok := locals[host+"|"+r.Peer]; ok {
				peer = host + "/" + p
			}

			from, to := self, peer
			if r.Dir == "in" {
				from, to = peer, self
			}
			unique[store.Record{Process: from, Dir: "out", Peer: to, Port: r.Port}] = true
		}
	}

	out := make([]store.Record, 0, len(unique))
	for r := range unique {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]) < fmt.Sprint(out[j]) })
	return out
}
