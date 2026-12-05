# Dream11 HLD — go-diagrams

Generates Graphviz DOT diagrams for the HLD pack using [blushft/go-diagrams](https://github.com/blushft/go-diagrams).

## Prerequisites

- Go 1.22+
- Graphviz (`dot` on PATH)

Windows (winget):

```powershell
winget install GoLang.Go
winget install Graphviz.Graphviz
# restart terminal so PATH updates
```

## Generate

```powershell
cd diagrams
go mod tidy
go run ./cmd/generate
.\render.ps1
```

Output: `go-diagrams/*.dot`, `go-diagrams/*.png`, plus icon `assets/`.

**Icon note:** go-diagrams has no VoltDB/Aerospike/Cassandra icons — labels are authoritative; RDS/ElastiCache/DynamoDB icons are stand-ins only.
