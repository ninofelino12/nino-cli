package neon

import (
	"context"
	"database/sql"
	"time"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
)

func Open(dsn string) (*sql.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("neon database URL is not set; use 'nino-cli neon <url>' or --dsn")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("cannot connect to neon: %w", err)
	}
	return db, nil
}

func ListSchemas(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT schema_name FROM information_schema.schemata WHERE schema_name NOT IN ('pg_catalog','information_schema','pg_toast') AND schema_name NOT LIKE 'pg_%' ORDER BY schema_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type ColumnInfo struct {
	Name     string
	DataType string
	Nullable bool
	IsPK     bool
}

func ListColumnDetails(db *sql.DB, schema, table string) ([]ColumnInfo, error) {
	if schema == "" {
		schema = "public"
	}
	rows, err := db.Query("SELECT column_name, data_type, is_nullable FROM information_schema.columns WHERE table_schema=$1 AND table_name=$2 ORDER BY ordinal_position", schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ColumnInfo
	for rows.Next() {
		var c ColumnInfo
		var nullable string
		if err := rows.Scan(&c.Name, &c.DataType, &nullable); err != nil {
			return nil, err
		}
		c.Nullable = (nullable == "YES")
		c.IsPK = false
		out = append(out, c)
	}
	return out, rows.Err()
}

func Columns(db *sql.DB, schema, table string) ([]string, error) {
	if schema == "" {
		schema = "public"
	}
	rows, err := db.Query("SELECT column_name FROM information_schema.columns WHERE table_schema=$1 AND table_name=$2 ORDER BY ordinal_position", schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func PrimaryKey(db *sql.DB, schema, table string) (string, error) {
	if schema == "" {
		schema = "public"
	}
	q := "SELECT kcu.column_name FROM information_schema.table_constraints tc " +
		"JOIN information_schema.key_column_usage kcu ON tc.constraint_name = kcu.constraint_name AND tc.table_schema = kcu.table_schema " +
		"WHERE tc.constraint_type = 'PRIMARY KEY' AND tc.table_schema = $1 AND tc.table_name = $2 ORDER BY kcu.ordinal_position LIMIT 1"
	var name string
	err := db.QueryRow(q, schema, table).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}

func SelectRows(db *sql.DB, schema, table string, limit int) ([]map[string]any, error) {
	if schema == "" {
		schema = "public"
	}
	if limit <= 0 {
		limit = 100
	}
	q := fmt.Sprintf("SELECT * FROM %s.%s LIMIT %d", quoteIdent(schema), quoteIdent(table), limit)
	rows, err := db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		m := map[string]any{}
		for i, c := range cols {
			m[c] = normalizeValue(vals[i])
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func SelectRowByID(db *sql.DB, schema, table string, id any) (map[string]any, error) {
	if schema == "" {
		schema = "public"
	}
	pk, err := PrimaryKey(db, schema, table)
	if err != nil {
		return nil, err
	}
	q := fmt.Sprintf("SELECT * FROM %s.%s WHERE %s = $1", quoteIdent(schema), quoteIdent(table), quoteIdent(pk))
	rows, err := db.Query(q, toDBValue(id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		return nil, sql.ErrNoRows
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	m := map[string]any{}
	for i, c := range cols {
		m[c] = normalizeValue(vals[i])
	}
	return m, rows.Err()
}

func InsertRow(db *sql.DB, schema, table string, data map[string]any) (map[string]any, error) {
	if schema == "" {
		schema = "public"
	}
	cols, err := Columns(db, schema, table)
	if err != nil {
		return nil, err
	}
	// only provided columns
	var useCols []string
	var args []any
	for _, c := range cols {
		if v, ok := data[c]; ok {
			useCols = append(useCols, c)
			args = append(args, toDBValue(v))
		}
	}
	if len(useCols) == 0 {
		return nil, fmt.Errorf("no columns provided")
	}
	quoted := make([]string, len(useCols))
	ph := make([]string, len(useCols))
	for i, c := range useCols {
		quoted[i] = quoteIdent(c)
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	q := fmt.Sprintf("INSERT INTO %s.%s (%s) VALUES (%s) RETURNING %s",
		quoteIdent(schema), quoteIdent(table), strings.Join(quoted, ", "), strings.Join(ph, ", "), strings.Join(quoted, ", "))
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, fmt.Errorf("insert failed")
	}
	vals := make([]any, len(useCols))
	ptrs := make([]any, len(useCols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	m := map[string]any{}
	for i, c := range useCols {
		m[c] = normalizeValue(vals[i])
	}
	return m, rows.Err()
}

func UpdateRow(db *sql.DB, schema, table string, id any, data map[string]any) error {
	if schema == "" {
		schema = "public"
	}
	pk, err := PrimaryKey(db, schema, table)
	if err != nil {
		return err
	}
	cols, err := Columns(db, schema, table)
	if err != nil {
		return err
	}
	var setCols []string
	var args []any
	i := 1
	for _, c := range cols {
		if c == pk {
			continue
		}
		if v, ok := data[c]; ok {
			setCols = append(setCols, fmt.Sprintf("%s = $%d", quoteIdent(c), i))
			args = append(args, toDBValue(v))
			i++
		}
	}
	if len(setCols) == 0 {
		return fmt.Errorf("no columns to update")
	}
	args = append(args, toDBValue(id))
	q := fmt.Sprintf("UPDATE %s.%s SET %s WHERE %s = $%d",
		quoteIdent(schema), quoteIdent(table), strings.Join(setCols, ", "), quoteIdent(pk), i)
	_, err = db.Exec(q, args...)
	return err
}

func DeleteRow(db *sql.DB, schema, table string, id any) error {
	if schema == "" {
		schema = "public"
	}
	pk, err := PrimaryKey(db, schema, table)
	if err != nil {
		return err
	}
	q := fmt.Sprintf("DELETE FROM %s.%s WHERE %s = $1", quoteIdent(schema), quoteIdent(table), quoteIdent(pk))
	_, err = db.Exec(q, toDBValue(id))
	return err
}

func normalizeValue(v any) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}

func toDBValue(v any) any {
	if f, ok := v.(float64); ok {
		if f == float64(int64(f)) {
			return int64(f)
		}
		return f
	}
	return v
}

func ListColumns(db *sql.DB, schema, table string) ([]string, error) {
	if schema == "" {
		schema = "public"
	}
	rows, err := db.Query("SELECT column_name FROM information_schema.columns WHERE table_schema = $1 AND table_name = $2 ORDER BY ordinal_position", schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func QueryRows(db *sql.DB, schema, table string, limit int) ([]string, [][]string, error) {
	if schema == "" {
		schema = "public"
	}
	cols, err := ListColumns(db, schema, table)
	if err != nil {
		return nil, nil, err
	}
	if len(cols) == 0 {
		return nil, nil, fmt.Errorf("table %q not found in schema %q", table, schema)
	}
	q := fmt.Sprintf("SELECT * FROM %s.%s", quoteIdent(schema), quoteIdent(table))
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := db.Query(q)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var out [][]string
	for rows.Next() {
		raw := make([]sql.RawBytes, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return cols, nil, err
		}
		row := make([]string, len(cols))
		for i, r := range raw {
			if r == nil {
				row[i] = "NULL"
			} else {
				row[i] = string(r)
			}
		}
		out = append(out, row)
	}
	return cols, out, rows.Err()
}

func quoteIdent(s string) string {
	return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
}

func ListTables(db *sql.DB, schema string) ([]string, error) {
	if schema == "" {
		schema = "public"
	}
	rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = $1 AND table_type = 'BASE TABLE' ORDER BY table_name", schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

type ForeignKey struct {
	ChildTable  string
	ChildColumn string
	ParentTable string
}

func ListForeignKeys(db *sql.DB, schema string) ([]ForeignKey, error) {
	if schema == "" {
		schema = "public"
	}
	q := "SELECT tc.table_name, kcu.column_name, ccu.table_name " +
		"FROM information_schema.table_constraints AS tc " +
		"JOIN information_schema.key_column_usage AS kcu " +
		"  ON tc.constraint_name = kcu.constraint_name AND tc.table_schema = kcu.table_schema " +
		"JOIN information_schema.constraint_column_usage AS ccu " +
		"  ON ccu.constraint_name = tc.constraint_name AND ccu.table_schema = tc.table_schema " +
		"WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_schema = $1 " +
		"ORDER BY ccu.table_name, tc.table_name"
	rows, err := db.Query(q, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForeignKey
	for rows.Next() {
		var fk ForeignKey
		if err := rows.Scan(&fk.ChildTable, &fk.ChildColumn, &fk.ParentTable); err != nil {
			return nil, err
		}
		out = append(out, fk)
	}
	return out, rows.Err()
}