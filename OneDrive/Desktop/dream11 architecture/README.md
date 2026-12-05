# Dream11-style Fantasy Cricket — Architecture HLD

Open-source **high-level design** for a Dream11-class fantasy cricket platform: contests, live scoring, leaderboards, wallet, and cricket data provider choice.

> Reconstructed from **public** Dream11 engineering posts / AWS talks + blueprint sections. Not affiliated with Dream11.

## Start here

1. **[ARCHITECTURE.md](./ARCHITECTURE.md)** — full HLD document  
2. **[diagrams/go-diagrams/00-full-architecture.png](./diagrams/go-diagrams/00-full-architecture.png)** — combined architecture diagram  

## Docs

| Doc | Topic |
|-----|--------|
| [docs/hld/00-overview.md](./docs/hld/00-overview.md) | Context & scale |
| [docs/hld/01-contest-inventory-join.md](./docs/hld/01-contest-inventory-join.md) | Contests, VoltDB, Aerospike key seeding |
| [docs/hld/02-scoring-leaderboard.md](./docs/hld/02-scoring-leaderboard.md) | Kafka, Spark salting, Cassandra, local Redis |
| [docs/hld/03-wallet-ledger.md](./docs/hld/03-wallet-ledger.md) | Wallet / ledger |
| [docs/hld/04-cricket-data-provider.md](./docs/hld/04-cricket-data-provider.md) | Entity Sport Pro vs Sportradar |

## Diagrams

Generated with [blushft/go-diagrams](https://github.com/blushft/go-diagrams):

```powershell
cd diagrams
go run ./cmd/generate
.\render.ps1
```

## License

MIT — use and share freely. See [LICENSE](./LICENSE).
