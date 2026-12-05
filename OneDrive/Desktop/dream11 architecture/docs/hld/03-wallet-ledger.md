# 03 — Wallet & Ledger Deep-Dive

## 1. Problem

Money must stay correct under retries, partial failures between Contest (VoltDB) and Wallet, duplicate settlement events, and payment-gateway webhooks — while contest inventory caches remain eventually consistent.

## 2. Design goals

| Goal | Implication |
|------|-------------|
| No silent fund loss | Append-only ledger; reversible only via compensating entries |
| Idempotent APIs | Client / PGW / settlement keys unique |
| Isolation | Wallet never depends on Aerospike or Spark for balances |
| Auditability | Every balance change is a ledger row |

## 3. Domain model

### Accounts (per user)

- `cash` — deposited money
- `winnings` — contest prizes (withdrawable per product rules)
- `bonus` — promotional (often entry-only, not withdrawable)

Spend order on join is a product rule (e.g. bonus → cash → winnings). Encode in one hold that records per-bucket splits.

### Ledger entry

```text
LedgerEntry {
  id, user_id, account_type,
  amount,          // signed: credit +, debit -
  entry_type,      // deposit|hold|capture|release|payout|withdraw|adjust
  ref_type, ref_id,// contest, pgw_txn, settlement_batch, ...
  idempotency_key,
  created_at
}
```

Balance for an account = sum(entries) **or** a maintained `balances` row updated in the same serializable / row-locked transaction.

### Holds

```text
Hold {
  id, user_id, amount, splits[],
  status,          // open|captured|released
  contest_id?,
  idempotency_key
}
```

## 4. Flows

### 4.1 Deposit

1. Client initiates PGW payment.
2. PGW webhook / confirm → Wallet credits ledger with `idempotency_key = pgw_txn_id`.
3. Duplicate webhooks no-op.

### 4.2 Contest join (with Contest service)

1. `hold(entry_fee)` — reserves funds.
2. Contest service `TryJoin` on **VoltDB**.
3. JOINED → `capture(hold)` (hold becomes final debit).
4. FULL / error → `release(hold)`.

### 4.3 Settlement / payout

1. Final leaderboard cycle published.
2. Prize engine computes `{contestId, userId, amount, version}`.
3. Wallet `payout` credits winnings with unique key `(contest_id, user_id, settlement_version)`.
4. Notify user asynchronously.

### 4.4 Withdraw

1. Debit `winnings` (pending).
2. Call PGW payout.
3. On success finalize; on fail compensate (credit back) and mark failed.

## 5. Storage & messaging

| Piece | Role |
|-------|------|
| Relational DB (sharded by `user_id` at scale) | Ledger, holds, balances |
| Outbox table | Reliably emit join-confirmed, payout-done, etc. |
| Kafka / SQS | Consumers: notifications, analytics, reconciliation |
| PGW adapters | Deposit/withdraw; never bypass ledger |

## 6. Failure matrix

| Scenario | Resolution |
|----------|------------|
| Hold OK, VoltDB fail | Release hold |
| VoltDB OK, capture fail | Retry capture from outbox / reconciliation job |
| Capture OK, client timeout | Join exists; read model eventually shows it; idempotent retry returns success |
| Duplicate settlement | Unique key → no-op |
| PGW webhook duplicate | Idempotent deposit |
| Contests cancelled | Release open holds; reverse captures with compensating credits per policy |

## 7. Consistency boundary

```
Aerospike / Cassandra  =  eventually consistent UX data
VoltDB join            =  capacity truth
Wallet ledger          =  money truth
```

Contest API must **not** treat Aerospike spots as permission to take money. Money moves only after / with VoltDB join + ledger transitions.

## 8. Blueprint APIs (indicative)

```text
POST /wallet/deposits/confirm     { pgwTxnId, amount, ... }
POST /wallet/holds                { amount, contestId, idempotencyKey }
POST /wallet/holds/{id}/capture
POST /wallet/holds/{id}/release
POST /wallet/payouts              { contestId, userId, amount, settlementVersion }
POST /wallet/withdrawals          { amount, destination, idempotencyKey }
GET  /wallet/balance
GET  /wallet/ledger?cursor=
```

## 9. Security & controls

- Service-to-service auth for Contest → Wallet
- Row-level lock / serializable tx per `user_id` balance update
- Immutable ledger (corrections = new entries)
- Recon jobs: open holds older than N minutes; VoltDB joins vs captures mismatch
