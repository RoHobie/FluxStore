package db

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Connect() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_NAME"),
		)
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("parse db config: %w", err)
	}

	cfg.MaxConns = 25
	cfg.MinConns = 5
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}

	Pool = pool
	return nil
}

func RunSchema() error {
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}

	_, err = Pool.Exec(context.Background(), string(schema))
	if err != nil {
		return fmt.Errorf("run schema: %w", err)
	}

	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}

// ── Users ─────────────────────────────────────────────────────────────────────

const (
	QueryCreateUser  = `INSERT INTO users (email, password, name, role) VALUES ($1, $2, $3, $4) RETURNING id, email, name, role, created_at`
	QueryGetUserByEmail = `SELECT id, email, password, name, role, created_at FROM users WHERE email = $1`
	QueryGetUserByID    = `SELECT id, email, password, name, role, created_at FROM users WHERE id = $1`
)

// ── Categories ────────────────────────────────────────────────────────────────

const QueryGetCategories = `SELECT id, name, slug FROM categories ORDER BY name`

// ── Products ──────────────────────────────────────────────────────────────────

const (
	QueryCreateProduct = `
		INSERT INTO products (name, description, price, stock, category_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, price, stock, category_id, created_at`

	QueryGetProductByID = `
		SELECT p.id, p.name, p.description, p.price, p.stock, p.category_id, p.created_at,
		       c.id as cat_id, c.name as cat_name, c.slug as cat_slug
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		WHERE p.id = $1`

	QueryDeleteProduct = `DELETE FROM products WHERE id = $1`

	QueryCountProducts = `SELECT COUNT(*) FROM products p WHERE 1=1`
)

// BuildProductListQuery dynamically builds the paginated product query.
func BuildProductListQuery(categoryID *int, minPrice, maxPrice *float64, search string, page, limit int) (string, []interface{}) {
	where := []string{}
	args := []interface{}{}
	idx := 1

	if categoryID != nil {
		where = append(where, fmt.Sprintf("p.category_id = $%d", idx))
		args = append(args, *categoryID)
		idx++
	}
	if minPrice != nil {
		where = append(where, fmt.Sprintf("p.price >= $%d", idx))
		args = append(args, *minPrice)
		idx++
	}
	if maxPrice != nil {
		where = append(where, fmt.Sprintf("p.price <= $%d", idx))
		args = append(args, *maxPrice)
		idx++
	}
	if search != "" {
		where = append(where, fmt.Sprintf("(p.name ILIKE $%d OR p.description ILIKE $%d)", idx, idx))
		args = append(args, "%"+search+"%")
		idx++
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	offset := (page - 1) * limit

	query := fmt.Sprintf(`
		SELECT p.id, p.name, p.description, p.price, p.stock, p.category_id, p.created_at,
		       c.id as cat_id, c.name as cat_name, c.slug as cat_slug
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		%s
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d`,
		whereClause, idx, idx+1,
	)

	args = append(args, limit, offset)
	return query, args
}

func BuildCountQuery(categoryID *int, minPrice, maxPrice *float64, search string) (string, []interface{}) {
	where := []string{}
	args := []interface{}{}
	idx := 1

	if categoryID != nil {
		where = append(where, fmt.Sprintf("p.category_id = $%d", idx))
		args = append(args, *categoryID)
		idx++
	}
	if minPrice != nil {
		where = append(where, fmt.Sprintf("p.price >= $%d", idx))
		args = append(args, *minPrice)
		idx++
	}
	if maxPrice != nil {
		where = append(where, fmt.Sprintf("p.price <= $%d", idx))
		args = append(args, *maxPrice)
		idx++
	}
	if search != "" {
		where = append(where, fmt.Sprintf("(p.name ILIKE $%d OR p.description ILIKE $%d)", idx, idx))
		args = append(args, "%"+search+"%")
		idx++
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	return fmt.Sprintf("SELECT COUNT(*) FROM products p %s", whereClause), args
}

// ── Orders ────────────────────────────────────────────────────────────────────

const (
	QueryCreateOrder = `
		INSERT INTO orders (user_id, total)
		VALUES ($1, $2)
		RETURNING id, user_id, status, total, created_at`

	QueryCreateOrderItem = `
		INSERT INTO order_items (order_id, product_id, quantity, unit_price)
		VALUES ($1, $2, $3, $4)`

	QueryDeductStock = `
		UPDATE products SET stock = stock - $1
		WHERE id = $2 AND stock >= $1
		RETURNING stock`

	QueryGetOrdersByUser = `
		SELECT id, user_id, status, total, created_at
		FROM orders WHERE user_id = $1
		ORDER BY created_at DESC`

	QueryGetOrderByID = `
		SELECT id, user_id, status, total, created_at
		FROM orders WHERE id = $1`

	QueryGetOrderItems = `
		SELECT id, order_id, product_id, quantity, unit_price
		FROM order_items WHERE order_id = $1`

	QueryUpdateOrderStatus = `
		UPDATE orders SET status = $1 WHERE id = $2
		RETURNING id, user_id, status, total, created_at`

	QueryGetAllOrders = `
		SELECT id, user_id, status, total, created_at
		FROM orders ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`
)
