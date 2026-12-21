# `sqlc` Side-by-Side Reference

This directory provides a complete, runnable [`sqlc`](https://sqlc.dev/) companion to the raw `pgx` queries used in `internal/`. The application services under `internal/` intentionally keep their hand-written SQL unchanged so learners can compare both approaches side by side:

- **Raw `pgx` execution:** `internal/{cart,customer,order,payment,product,shipping}`
- **Generated type-safe `sqlc` code:** `sqlc/queries/` -> `sqlc/gen/`
- **Runnable examples (offline via `pgxmock` + optional live Postgres):** `sqlc/example_test.go`

## Directory layout

| Path | Purpose |
| --- | --- |
| `sqlc.yml` | `sqlc` v2 config targeting PostgreSQL (`pgx/v5`, `emit_interface: true`, `emit_json_tags: true`), reading migrations from `../internal/store/migrations` and emitting Go code into `gen/`. |
| `queries/cart.sql` | Cart queries and checkout replay lookup (`internal/cart/cart.go`). |
| `queries/customers.sql` | Customer registration, profile CRUD, password reset, and 2FA updates (`internal/customer/service.go`). |
| `queries/orders.sql` | Order creation, item inserts, listings, admin state transitions, and order-detail enrichment (`internal/order/`). |
| `queries/payments.sql` | Idempotent charges, refunds, and order payment status updates (`internal/payment/service.go`). |
| `queries/products.sql` | Product CRUD, search pagination, soft-delete, and `FOR UPDATE` stock reservation (`internal/product/product.go`). |
| `queries/shipping.sql` | Shipment creation, updates, tracking, and order shipping transitions (`internal/shipping/shipping.go`). |
| `gen/` | Generated `Queries`, `DBTX`, `Querier` interface, enums/models, and per-file query methods (`go build ./sqlc/gen`). |
| `example_test.go` | Self-contained tests demonstrating `sqlc` query annotations, parameter options, transactions, and interface mocking. |

## Patterns demonstrated in `example_test.go`

1. **`:one` & `pgx.ErrNoRows`** (`TestSQLC_OneQueriesAndNotFound`) — `INSERT ... RETURNING` (`CreateCustomer`) and single-row lookup (`FindByID`).
2. **`:many` & `sqlc.arg()`** (`TestSQLC_ManyQueriesAndNamedArgs`) — paginated lists with named filter parameters (`GetActiveProducts` with `sqlc.arg(search)`, `ListThroughAdmin` with `sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::order_status`).
3. **`:exec` vs `:execrows`** (`TestSQLC_ExecVsExecRows`) — fire-and-forget upserts (`UpsertCartItem`) vs checking `RowsAffected()` (`UpdateCartItemQty`) to distinguish missing rows (`404`) from no-ops.
4. **`sqlc.narg()` & `pgtype` nullables** (`TestSQLC_NullableTypesAndPartialUpdates`) — partial `COALESCE` updates (`UpdateProduct` using `pgtype.Int8`/`pgtype.Text`/`pgtype.Int4`), nullable columns (`CreateNewOrders` with `pgtype.Text`), and `pgtype.UUID` + enum parameters (`MarkChargeProvider`).
5. **Transactions with `WithTx`** (`TestSQLC_TransactionsWithTx`) — binding `*gen.Queries` to a `pgx.Tx` via `queries.WithTx(tx)` for `SELECT ... FOR UPDATE` (`AdminLevelChange`) followed by `UPDATE` (`ProcessUpdate`).
6. **`gen.Querier` interface** (`TestSQLC_QuerierInterface`) — accepting `gen.Querier` so application helpers work identically with a pure Go stub (`stubQuerier`) or `*gen.Queries`.
7. **Live `pgxpool` usage** (`TestSQLC_LivePoolExample`) — wiring `pgxpool.New` -> `gen.New(pool)` against a real PostgreSQL database.

## Common commands

Regenerate `sqlc/gen` after editing any `.sql` file in `sqlc/queries/`:

```bash
sqlc generate -f sqlc/sqlc.yml
```

Compile-check queries without writing files:

```bash
sqlc compile -f sqlc/sqlc.yml
```

Run the offline `sqlc` example tests (uses `pgxmock`, no database required):

```bash
go test -v ./sqlc/...
```

Run the live PostgreSQL example against a running database:

```bash
DATABASE_URL="postgres://postgres:postgres@localhost:5432/shop?sslmode=disable" \
  go test -v -run TestSQLC_LivePoolExample ./sqlc/...
```
