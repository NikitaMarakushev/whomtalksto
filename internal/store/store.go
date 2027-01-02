package store

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"

	"whomtalksto/internal/collect"
)

const schema = `
CREATE TABLE IF NOT EXISTS conns (
	process    TEXT    NOT NULL,
	dir        TEXT    NOT NULL,
	local      TEXT    NOT NULL,
	peer       TEXT    NOT NULL,
	port       INTEGER NOT NULL,
	seen       INTEGER NOT NULL,
	first_seen INTEGER NOT NULL,
	last_seen  INTEGER NOT NULL,
	PRIMARY KEY (process, dir, local, peer, port)
)`

const upsert = `
INSERT INTO conns VALUES (?, ?, ?, ?, ?, 1, ?, ?)
ON CONFLICT (process, dir, local, peer, port)
DO UPDATE SET seen = seen + 1, last_seen = excluded.last_seen`

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Save(conns []collect.Conn, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	done := map[collect.Conn]bool{}
	for _, c := range conns {
		c.PID = 0
		if done[c] {
			continue
		}
		done[c] = true
		ts := now.Unix()

		if _, err := tx.Exec(upsert, c.Process, c.Dir, c.Local.String(), c.Peer.String(), c.Port, ts, ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}
