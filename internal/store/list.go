package store

type Record struct {
	Process   string `json:"process"`
	Dir       string `json:"dir"`
	Local     string `json:"local"`
	Peer      string `json:"peer"`
	Port      uint16 `json:"port"`
	Seen      int    `json:"seen"`
	FirstSeen int64  `json:"first_seen"`
	LastSeen  int64  `json:"last_seen"`
}

func (s *Store) List() ([]Record, error) {
	rows, err := s.db.Query(`SELECT process, dir, local, peer, port, seen, first_seen, last_seen
		FROM conns ORDER BY seen DESC, process, peer`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Record{}
	for rows.Next() {
		var r Record
		
		if err := rows.Scan(&r.Process, &r.Dir, &r.Local, &r.Peer, &r.Port, &r.Seen, &r.FirstSeen, &r.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
