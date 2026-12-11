package sqlc_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/bobhuang1/GoLang/sqlc/gen"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pashagolub/pgxmock/v5"
)

// newMockQueries builds a *gen.Queries backed by pgxmock so every sqlc
// feature below can run and pass without a live PostgreSQL instance.
func newMockQueries(t *testing.T) (pgxmock.PgxPoolIface, *gen.Queries) {
	t.Helper()
	pool, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock.NewPool: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool, gen.New(pool)
}

// 1. :one queries — INSERT ... RETURNING, single-row SELECT, and pgx.ErrNoRows.
func TestSQLC_OneQueriesAndNotFound(t *testing.T) {
	ctx := context.Background()
	pool, q := newMockQueries(t)
	now := time.Now().UTC()

	// INSERT ... RETURNING (:one) takes a generated Params struct and returns a Row struct.
	pool.ExpectQuery(`INSERT INTO customers`).
		WithArgs("alice@example.com", "hashed-pw", "Alice").
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "email", "full_name", "is_admin", "totp_enabled", "created_at",
		}).AddRow(int64(1), "alice@example.com", "Alice", false, false, now))

	created, err := q.CreateCustomer(ctx, gen.CreateCustomerParams{
		Email:        "alice@example.com",
		PasswordHash: "hashed-pw",
		FullName:     "Alice",
	})
	if err != nil {
		t.Fatalf("CreateCustomer: %v", err)
	}
	if created.ID != 1 || created.Email != "alice@example.com" {
		t.Fatalf("unexpected customer row: %+v", created)
	}

	// Single-arg :one query returning pgx.ErrNoRows when missing.
	pool.ExpectQuery(`SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at FROM orders WHERE id = \$1`).
		WithArgs(int64(999)).
		WillReturnError(pgx.ErrNoRows)

	_, err = q.FindByID(ctx, 999)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// 2. :many queries — slices, pagination, and sqlc.arg() optional filters.
func TestSQLC_ManyQueriesAndNamedArgs(t *testing.T) {
	ctx := context.Background()
	pool, q := newMockQueries(t)
	now := time.Now().UTC()

	// sqlc.arg(search) generates a clean `Search string` field on GetActiveProductsParams.
	pool.ExpectQuery(`SELECT id, sku, name, description, price_cents, currency, stock, active, created_at FROM products`).
		WithArgs(int32(20), int32(0), "%mug%").
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "sku", "name", "description", "price_cents", "currency", "stock", "active", "created_at",
		}).AddRow(int64(7), "MUG-01", "Gopher Mug", "Ceramic", int64(1500), "usd", int32(12), true, now))

	products, err := q.GetActiveProducts(ctx, gen.GetActiveProductsParams{
		Limit:  20,
		Offset: 0,
		Search: "%mug%",
	})
	if err != nil {
		t.Fatalf("GetActiveProducts: %v", err)
	}
	if len(products) != 1 || products[0].Sku != "MUG-01" {
		t.Fatalf("unexpected products: %+v", products)
	}

	// sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::order_status
	// keeps Status typed as string so "" disables the filter cleanly.
	pool.ExpectQuery(`SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at FROM orders`).
		WithArgs(int32(10), int32(0), "").
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "customer_id", "status", "total_cents", "currency", "version", "created_at", "updated_at",
		}).AddRow(int64(42), int64(1), "paid", int64(3000), "usd", int32(2), now, now))

	orders, err := q.ListThroughAdmin(ctx, gen.ListThroughAdminParams{
		Limit:  10,
		Offset: 0,
		Status: "",
	})
	if err != nil {
		t.Fatalf("ListThroughAdmin: %v", err)
	}
	if len(orders) != 1 || orders[0].Status != gen.OrderStatusPaid {
		t.Fatalf("unexpected orders: %+v", orders)
	}

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// 3. :exec vs :execrows — fire-and-forget writes vs checking RowsAffected().
func TestSQLC_ExecVsExecRows(t *testing.T) {
	ctx := context.Background()
	pool, q := newMockQueries(t)

	// :exec returns only error (e.g., UPSERT where 1 row is always affected).
	pool.ExpectExec(`INSERT INTO cart_items`).
		WithArgs(int64(1), int64(7), int32(2)).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	if err := q.UpsertCartItem(ctx, gen.UpsertCartItemParams{
		CustomerID: 1,
		ProductID:  7,
		Qty:        2,
	}); err != nil {
		t.Fatalf("UpsertCartItem: %v", err)
	}

	// :execrows returns (int64, error) so callers can detect 0 rows -> 404 NotFound.
	pool.ExpectExec(`UPDATE cart_items SET qty = \$3`).
		WithArgs(int64(1), int64(999), int32(5)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	affected, err := q.UpdateCartItemQty(ctx, gen.UpdateCartItemQtyParams{
		CustomerID: 1,
		ProductID:  999,
		Qty:        5,
	})
	if err != nil {
		t.Fatalf("UpdateCartItemQty: %v", err)
	}
	if affected != 0 {
		t.Fatalf("expected 0 affected rows, got %d", affected)
	}

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// 4. sqlc.narg() & pgtype nullables — partial COALESCE updates and nullable TEXT/UUID.
func TestSQLC_NullableTypesAndPartialUpdates(t *testing.T) {
	ctx := context.Background()
	pool, q := newMockQueries(t)
	now := time.Now().UTC()

	// sqlc.narg(price_cents) -> pgtype.Int8; Valid: false sends NULL so COALESCE keeps old value.
	newPrice := pgtype.Int8{Int64: 1999, Valid: true}
	unsetDesc := pgtype.Text{Valid: false}
	unsetStock := pgtype.Int4{Valid: false}

	pool.ExpectExec(`UPDATE products SET`).
		WithArgs("", "Gopher Mug v2", unsetDesc, newPrice, "", unsetStock, int64(7)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	if err := q.UpdateProduct(ctx, gen.UpdateProductParams{
		ID:          7,
		Name:        "Gopher Mug v2",
		Description: unsetDesc,
		PriceCents:  newPrice,
		Stock:       unsetStock,
	}); err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}

	// Nullable idempotency_key on orders uses pgtype.Text.
	idemKey := pgtype.Text{String: "checkout-key-1", Valid: true}
	pool.ExpectQuery(`INSERT INTO orders`).
		WithArgs(int64(1), int64(1999), "usd", idemKey).
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "customer_id", "status", "total_cents", "currency", "version", "created_at", "updated_at",
		}).AddRow(int64(10), int64(1), "pending", int64(1999), "usd", int32(1), now, now))

	orderRow, err := q.CreateNewOrders(ctx, gen.CreateNewOrdersParams{
		CustomerID:     1,
		TotalCents:     1999,
		Currency:       "usd",
		IdempotencyKey: idemKey,
	})
	if err != nil {
		t.Fatalf("CreateNewOrders: %v", err)
	}
	if orderRow.ID != 10 {
		t.Fatalf("unexpected order id: %d", orderRow.ID)
	}

	// pgtype.UUID parameter for UUID-typed queries (e.g., MarkChargeProvider).
	var chargeUUID pgtype.UUID
	if err := chargeUUID.Scan("11111111-1111-1111-1111-111111111111"); err != nil {
		t.Fatalf("chargeUUID.Scan: %v", err)
	}
	pool.ExpectExec(`UPDATE charges SET status = \$2::charge_status`).
		WithArgs(chargeUUID, gen.ChargeStatusPending, "ch_provider_123").
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	if err := q.MarkChargeProvider(ctx, gen.MarkChargeProviderParams{
		Column1:          chargeUUID,
		Column2:          gen.ChargeStatusPending,
		ProviderChargeID: "ch_provider_123",
	}); err != nil {
		t.Fatalf("MarkChargeProvider: %v", err)
	}

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// 5. Transactions — queries.WithTx(tx) binds all sqlc methods to a pgx.Tx.
func TestSQLC_TransactionsWithTx(t *testing.T) {
	ctx := context.Background()
	pool, queries := newMockQueries(t)
	now := time.Now().UTC()

	pool.ExpectBegin()
	pool.ExpectQuery(`SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at FROM orders WHERE id = \$1 FOR UPDATE`).
		WithArgs(int64(42)).
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "customer_id", "status", "total_cents", "currency", "version", "created_at", "updated_at",
		}).AddRow(int64(42), int64(1), "paid", int64(3000), "usd", int32(1), now, now))
	pool.ExpectExec(`UPDATE orders SET status = \$2, version = version \+ 1`).
		WithArgs(int64(42), gen.OrderStatusProcessing, int32(1)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	pool.ExpectCommit()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// WithTx returns a *gen.Queries bound to tx (or use gen.New(tx) directly).
	qtx := queries.WithTx(tx)

	locked, err := qtx.AdminLevelChange(ctx, 42)
	if err != nil {
		t.Fatalf("AdminLevelChange: %v", err)
	}
	if locked.Status != gen.OrderStatusPaid {
		t.Fatalf("expected paid, got %s", locked.Status)
	}

	if err := qtx.ProcessUpdate(ctx, gen.ProcessUpdateParams{
		ID:      locked.ID,
		Status:  gen.OrderStatusProcessing,
		Version: locked.Version,
	}); err != nil {
		t.Fatalf("ProcessUpdate: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// 6. emit_interface: true — depend on gen.Querier so callers can swap real DB
// and stub/fake implementations without mocking SQL strings.
type stubQuerier struct {
	gen.Querier // embed so only the methods under test need to be overridden
	profile     gen.GetCustomerProfileRow
	err         error
}

func (s *stubQuerier) GetCustomerProfile(_ context.Context, _ int64) (gen.GetCustomerProfileRow, error) {
	return s.profile, s.err
}

func loadCustomerEmail(ctx context.Context, q gen.Querier, id int64) (string, error) {
	p, err := q.GetCustomerProfile(ctx, id)
	if err != nil {
		return "", err
	}
	return p.Email, nil
}

func TestSQLC_QuerierInterface(t *testing.T) {
	ctx := context.Background()

	// Works with a pure Go stub implementing gen.Querier:
	stub := &stubQuerier{
		profile: gen.GetCustomerProfileRow{ID: 5, Email: "bob@example.com"},
	}
	email, err := loadCustomerEmail(ctx, stub, 5)
	if err != nil || email != "bob@example.com" {
		t.Fatalf("stubQuerier got (%q, %v)", email, err)
	}

	// And the exact same function accepts *gen.Queries backed by pgxpool / pgxmock:
	pool, q := newMockQueries(t)
	pool.ExpectQuery(`SELECT id, email, full_name, is_admin, totp_enabled, created_at FROM customers`).
		WithArgs(int64(5)).
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "email", "full_name", "is_admin", "totp_enabled", "created_at",
		}).AddRow(int64(5), "bob@example.com", "Bob", false, false, time.Now().UTC()))

	email, err = loadCustomerEmail(ctx, q, 5)
	if err != nil || email != "bob@example.com" {
		t.Fatalf("mock *gen.Queries got (%q, %v)", email, err)
	}
	if err := pool.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// 7. Live pgxpool wiring reference — skipped unless DATABASE_URL is set.
func TestSQLC_LivePoolExample(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("set DATABASE_URL to run live PostgreSQL sqlc example")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	defer pool.Close()

	q := gen.New(pool)
	_, err = q.GetActiveProducts(ctx, gen.GetActiveProductsParams{
		Limit:  5,
		Offset: 0,
		Search: "",
	})
	if err != nil {
		t.Fatalf("GetActiveProducts: %v", err)
	}
}
