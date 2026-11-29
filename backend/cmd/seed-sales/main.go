// Command seed-sales mengisi data penjualan dummy (default 60 hari terakhir)
// supaya dashboard dan laporan terlihat ramai. Bukan alur bisnis nyata:
// hanya menyuntik baris orders/order_items/payments yang konsisten dengan
// query dashboard, tanpa menyentuh inventory atau stock_movements.
//
// Jalankan dari folder backend/ setelah seed dan seed-domain:
//
//	go run ./cmd/seed-sales            # 60 hari terakhir
//	go run ./cmd/seed-sales -days 90   # rentang lain
//	go run ./cmd/seed-sales -reset     # hapus data seed lalu buat ulang
//
// Idempoten: bila pesanan bertanda SEED-SALES sudah ada, command berhenti.
package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
	_ "time/tzdata" // zona waktu portabel di Windows tanpa zoneinfo OS

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/ryunoo09/pos-food-beverage/backend/internal/config"
	"github.com/ryunoo09/pos-food-beverage/backend/internal/db"
)

// Penanda agar data seed bisa dikenali dan dihapus ulang.
const seedNote = "SEED-SALES"

// cogsRatio: perkiraan HPP sebagai persen dari harga jual, cukup untuk demo.
const cogsRatio = 40

type variant struct {
	productID   string
	productName string
	variantID   string
	variantName string
	price       int64
}

var serviceWeights = []struct {
	kind   string
	weight int
}{
	{"DINE_IN", 65}, {"TAKEAWAY", 20}, {"PICKUP", 8}, {"DELIVERY", 7},
}

// Jam ramai warung: dua puncak (makan siang dan malam).
var hourWeights = []struct {
	hour, weight int
}{
	{10, 2}, {11, 3}, {12, 6}, {13, 5}, {14, 3}, {15, 3},
	{16, 3}, {17, 4}, {18, 5}, {19, 7}, {20, 6}, {21, 3},
}

func main() {
	days := flag.Int("days", 60, "jumlah hari ke belakang yang diisi")
	reset := flag.Bool("reset", false, "hapus data seed lama lalu buat ulang")
	flag.Parse()

	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		fail("konfigurasi: %v", err)
	}
	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		fail("koneksi database: %v", err)
	}
	defer pool.Close()

	gen := &generator{rng: rand.New(rand.NewSource(20261129))}
	if err := gen.run(ctx, pool, *days, *reset); err != nil {
		fail("seed sales: %v", err)
	}
}

type generator struct {
	rng *rand.Rand
}

func (g *generator) run(ctx context.Context, pool *pgxpool.Pool, days int, reset bool) error {
	if days < 1 {
		return fmt.Errorf("days harus >= 1")
	}

	var businessID, outletID, tzName string
	if err := pool.QueryRow(ctx,
		`SELECT id, timezone FROM businesses ORDER BY created_at, id LIMIT 1`).
		Scan(&businessID, &tzName); err != nil {
		return fmt.Errorf("bisnis: jalankan cmd/seed dulu: %w", err)
	}
	if err := pool.QueryRow(ctx,
		`SELECT id FROM outlets WHERE business_id = $1 ORDER BY is_default DESC, created_at LIMIT 1`,
		businessID).Scan(&outletID); err != nil {
		return fmt.Errorf("outlet: jalankan cmd/seed dulu: %w", err)
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}

	userID, err := g.pickUser(ctx, pool, businessID)
	if err != nil {
		return err
	}
	variants, err := g.loadVariants(ctx, pool, businessID)
	if err != nil {
		return err
	}
	if len(variants) == 0 {
		return fmt.Errorf("tidak ada produk: jalankan cmd/seed-domain dulu")
	}
	methods, err := g.loadMethods(ctx, pool, outletID)
	if err != nil {
		return err
	}
	if len(methods) == 0 {
		return fmt.Errorf("tidak ada metode bayar: jalankan cmd/seed-domain dulu")
	}
	tableIDs, err := g.loadTables(ctx, pool, outletID)
	if err != nil {
		return err
	}

	var existing int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM orders WHERE outlet_id = $1 AND note = $2`,
		outletID, seedNote).Scan(&existing); err != nil {
		return fmt.Errorf("cek data seed: %w", err)
	}
	if existing > 0 && !reset {
		fmt.Printf("Sudah ada %d pesanan %s. Jalankan dengan -reset untuk buat ulang.\n", existing, seedNote)
		return nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if reset && existing > 0 {
		if _, err := tx.Exec(ctx,
			`DELETE FROM payments WHERE order_id IN
			   (SELECT id FROM orders WHERE outlet_id = $1 AND note = $2)`,
			outletID, seedNote); err != nil {
			return fmt.Errorf("hapus payment seed: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`DELETE FROM orders WHERE outlet_id = $1 AND note = $2`,
			outletID, seedNote); err != nil {
			return fmt.Errorf("hapus order seed: %w", err)
		}
		fmt.Printf("Menghapus %d pesanan %s lama.\n", existing, seedNote)
	}

	today := time.Now().In(loc)
	base := 1000 + g.rng.Intn(8000) // awal nomor acak agar tak bentrok nomor nyata
	seq := map[string]int{}
	created := 0

	for back := days - 1; back >= 0; back-- {
		day := today.AddDate(0, 0, -back)
		dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)

		shiftID, err := g.ensureShift(ctx, tx, outletID, userID, dayStart)
		if err != nil {
			return err
		}

		count := 28 + g.rng.Intn(18)
		if wd := dayStart.Weekday(); wd == time.Saturday || wd == time.Sunday {
			count = 40 + g.rng.Intn(21)
		}

		for i := 0; i < count; i++ {
			hour := pickWeightedHour(g)
			if back == 0 && hour > today.Hour() {
				// Jam belum lewat: tarik ke jam sekarang agar "Hari ini" tetap
				// berisi, bukan kosong saat seed dijalankan pagi.
				hour = today.Hour()
			}
			completedAt := dayStart.Add(time.Duration(hour)*time.Hour +
				time.Duration(g.rng.Intn(60))*time.Minute +
				time.Duration(g.rng.Intn(60))*time.Second)
			if err := g.insertOrder(ctx, tx, orderData{
				outletID: outletID, userID: userID, shiftID: shiftID,
				tableIDs: tableIDs, variants: variants, methods: methods,
				completedAt: completedAt, period: day.Format("20060102"),
				number: base + seq[dayStart.Format("20060102")] + 1,
			}); err != nil {
				return err
			}
			seq[dayStart.Format("20060102")]++
			created++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	fmt.Printf("Seed sales selesai: %d pesanan %s untuk %d hari terakhir.\n", created, seedNote, days)
	return nil
}

type orderData struct {
	outletID, userID, shiftID string
	tableIDs                  []string
	variants                  []variant
	methods                   []string
	completedAt               time.Time
	period                    string
	number                    int
}

func (g *generator) insertOrder(ctx context.Context, tx pgx.Tx, d orderData) error {
	kind := pickWeightedService(g)
	payFirst := kind != "DINE_IN"
	timing := "PAY_LATER"
	if payFirst {
		timing = "PAY_FIRST"
	}

	var tableID *string
	if kind == "DINE_IN" && len(d.tableIDs) > 0 {
		t := d.tableIDs[g.rng.Intn(len(d.tableIDs))]
		tableID = &t
	}

	lineCount := 1 + g.rng.Intn(5)
	var subtotal, cogs int64
	type line struct {
		v                  variant
		qty                int
		unitCogs, lineCogs int64
	}
	lines := make([]line, 0, lineCount)
	for i := 0; i < lineCount; i++ {
		v := d.variants[g.rng.Intn(len(d.variants))]
		qty := 1 + g.rng.Intn(3)
		unitCogs := v.price * cogsRatio / 100
		lines = append(lines, line{v: v, qty: qty, unitCogs: unitCogs, lineCogs: unitCogs * int64(qty)})
		subtotal += v.price * int64(qty)
		cogs += unitCogs * int64(qty)
	}

	createdAt := d.completedAt.Add(-time.Duration(15+g.rng.Intn(31)) * time.Minute)
	confirmedAt := createdAt.Add(time.Minute)
	orderNo := fmt.Sprintf("INV-%s-%04d", d.period, d.number)

	var orderID string
	err := tx.QueryRow(ctx,
		`INSERT INTO orders (outlet_id, order_no, service_type, status, payment_status,
		                     payment_timing, table_id, subtotal_amount, total_amount, paid_amount,
		                     total_cogs, shift_id, created_by, confirmed_by, confirmed_at,
		                     completed_at, note, created_at, updated_at)
		 VALUES ($1,$2,$3,'COMPLETED','PAID',$4,$5,$6,$6,$6,$7,$8,$9,$9,$10,$11,$12,$13,$11)
		 RETURNING id`,
		d.outletID, orderNo, kind, timing, tableID, money(subtotal), money(cogs),
		d.shiftID, d.userID, confirmedAt, d.completedAt, seedNote, createdAt).Scan(&orderID)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	for _, ln := range lines {
		if _, err := tx.Exec(ctx,
			`INSERT INTO order_items (order_id, product_id, variant_id,
			                          product_name_snapshot, variant_name_snapshot,
			                          quantity, unit_price, line_total, unit_cogs, line_cogs)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			orderID, ln.v.productID, ln.v.variantID, ln.v.productName, ln.v.variantName,
			ln.qty, money(ln.v.price), money(ln.v.price*int64(ln.qty)),
			money(ln.unitCogs), money(ln.lineCogs)); err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}

	for _, step := range []struct{ from, to string }{{"DRAFT", "CONFIRMED"}, {"CONFIRMED", "COMPLETED"}} {
		if _, err := tx.Exec(ctx,
			`INSERT INTO order_status_histories (order_id, from_status, to_status, changed_by, changed_at)
			 VALUES ($1,$2,$3,$4,$5)`,
			orderID, step.from, step.to, d.userID, d.completedAt); err != nil {
			return fmt.Errorf("insert status: %w", err)
		}
	}

	method := d.methods[g.rng.Intn(len(d.methods))]
	var cashReceived, change *int64
	if method == "CASH" {
		recv := ((subtotal + 999) / 1000) * 1000
		ch := recv - subtotal
		cashReceived, change = &recv, &ch
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO payments (outlet_id, order_id, shift_id, method_code, amount,
		                       cash_received, change_amount, status, idempotency_key,
		                       confirmation_type, received_by, paid_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,'SUCCESS',$8,'MANUAL',$9,$10)`,
		d.outletID, orderID, d.shiftID, method, money(subtotal),
		cashReceived, change, "seed-"+orderID, d.userID, d.completedAt); err != nil {
		return fmt.Errorf("insert payment: %w", err)
	}
	return nil
}

// ensureShift memakai ulang shift CLOSED milik user pada hari itu, atau
// membuat satu bila belum ada. Tanpa ini, setiap rerun menumpuk shift.
func (g *generator) ensureShift(ctx context.Context, tx pgx.Tx, outletID, userID string, day time.Time) (string, error) {
	var id string
	err := tx.QueryRow(ctx,
		`SELECT id FROM shifts
		 WHERE outlet_id = $1 AND user_id = $2
		   AND opened_at >= $3 AND opened_at < $4
		 ORDER BY opened_at LIMIT 1`,
		outletID, userID, day, day.AddDate(0, 0, 1)).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return "", fmt.Errorf("cari shift: %w", err)
	}

	opened := day.Add(9 * time.Hour)
	closed := day.Add(23 * time.Hour)
	err = tx.QueryRow(ctx,
		`INSERT INTO shifts (outlet_id, user_id, status, opened_at, opening_cash, closed_at)
		 VALUES ($1,$2,'CLOSED',$3,500000,$4) RETURNING id`,
		outletID, userID, opened, closed).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("buat shift: %w", err)
	}
	return id, nil
}

func (g *generator) pickUser(ctx context.Context, pool *pgxpool.Pool, businessID string) (string, error) {
	var id string
	err := pool.QueryRow(ctx,
		`SELECT id FROM users WHERE business_id = $1 AND is_active
		 ORDER BY (username = 'kasir') DESC, username LIMIT 1`, businessID).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("user kasir: jalankan cmd/seed dulu: %w", err)
	}
	return id, nil
}

func (g *generator) loadVariants(ctx context.Context, pool *pgxpool.Pool, businessID string) ([]variant, error) {
	rows, err := pool.Query(ctx,
		`SELECT p.id, p.name, pv.id, pv.name, pv.price::text
		 FROM products p JOIN product_variants pv ON pv.product_id = p.id
		 WHERE p.business_id = $1 AND p.is_active AND pv.is_active`, businessID)
	if err != nil {
		return nil, fmt.Errorf("produk: %w", err)
	}
	defer rows.Close()

	var out []variant
	for rows.Next() {
		var v variant
		var price string
		if err := rows.Scan(&v.productID, &v.productName, &v.variantID, &v.variantName, &price); err != nil {
			return nil, fmt.Errorf("scan produk: %w", err)
		}
		v.price = rupiah(price)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (g *generator) loadMethods(ctx context.Context, pool *pgxpool.Pool, outletID string) ([]string, error) {
	rows, err := pool.Query(ctx,
		`SELECT code FROM payment_methods WHERE outlet_id = $1 AND is_active ORDER BY sort_order`, outletID)
	if err != nil {
		return nil, fmt.Errorf("metode bayar: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		out = append(out, code)
	}
	return out, rows.Err()
}

func (g *generator) loadTables(ctx context.Context, pool *pgxpool.Pool, outletID string) ([]string, error) {
	rows, err := pool.Query(ctx,
		`SELECT id FROM tables WHERE outlet_id = $1 AND is_active`, outletID)
	if err != nil {
		return nil, fmt.Errorf("meja: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func pickWeightedService(g *generator) string {
	total := 0
	for _, s := range serviceWeights {
		total += s.weight
	}
	n := g.rng.Intn(total)
	for _, s := range serviceWeights {
		if n < s.weight {
			return s.kind
		}
		n -= s.weight
	}
	return "DINE_IN"
}

func pickWeightedHour(g *generator) int {
	total := 0
	for _, h := range hourWeights {
		total += h.weight
	}
	n := g.rng.Intn(total)
	for _, h := range hourWeights {
		if n < h.weight {
			return h.hour
		}
		n -= h.weight
	}
	return 12
}

// rupiah memakai decimal, bukan float, agar konsisten dengan aturan uang.
func rupiah(s string) int64 {
	d, err := decimal.NewFromString(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return d.IntPart()
}

func money(v int64) string {
	return fmt.Sprintf("%d.00", v)
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "seed sales gagal: "+format+"\n", args...)
	os.Exit(1)
}
