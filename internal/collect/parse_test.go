package collect

import (
	"strings"
	"testing"
)

const sample = `header
0: 00000000:0050 00000000:0000 0A 0:0 0:0 0 0 0 100
1: 0100000A:0050 0200000A:C350 01 0:0 0:0 0 0 0 101
2: 0100000A:C351 0300000A:1538 01 0:0 0:0 0 0 0 102
`

func TestParseAndDirection(t *testing.T) {
	socks, err := parseTCP(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	got := connections(socks, map[uint64]owner{101: {1, "nginx"}})
	if len(got) != 2 {
		t.Fatalf("got %d connections", len(got))
	}
	if got[0].Dir != "in" || got[0].Port != 80 {
		t.Errorf("in: %+v", got[0])
	}
	if got[1].Dir != "out" || got[1].Port != 5432 {
		t.Errorf("out: %+v", got[1])
	}
}
