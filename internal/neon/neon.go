package neon

import (
	"database/sql"
	"fmt"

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
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("cannot connect to neon: %w", err)
	}
	return db, nil
}

func ListSchemas(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT schema_name FROM information_schema.schemata WHERE schema_name NOT IN ('pg_toast') AND schema_name NOT LIKE 'pg_toast_temp_%' ORDER BY schema_name")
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