# whomtalksto

Shows which processes on a Linux host are talking to whom over TCP.

## Build

```bash
go build -o bin/whomtalksto ./cmd/whomtalksto
```

## Usage

```bash
sudo ./bin/whomtalksto now
```

## Test

```bash
go test ./...
```
EOF'

cat > README.md <<'EOF'
# whomtalksto

Shows which processes on a Linux host are talking to whom over TCP.

## Build

```bash
go build -o bin/whomtalksto ./cmd/whomtalksto
```

## Usage

```bash
sudo ./bin/whomtalksto now
```

## Test

```bash
go test ./...
```

## Watch

```bash
sudo ./bin/whomtalksto watch -interval 2s
sqlite3 -header -column whomtalksto.db "SELECT process, dir, peer, port, seen FROM conns ORDER BY seen DESC"
```

## Report

```bash
./bin/whomtalksto report
./bin/whomtalksto report -format json
./bin/whomtalksto report -format mermaid > map.mmd
```

## Merge

```bash
./bin/whomtalksto merge web:10.0.0.1=web.db db:10.0.0.2=db.db > map.mmd
```