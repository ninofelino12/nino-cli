package cmd

import (
	"database/sql"
	"fmt"
	"net"
	"strings"

	"nino-cli/internal/neon"
)

func isLANIP(ip net.IP) bool {
	v4 := ip.To4()
	if v4 == nil {
		return false
	}
	if v4[0] == 10 {
		return true
	}
	if v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31 {
		return true
	}
	if v4[0] == 192 && v4[1] == 168 {
		return true
	}
	if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
		return true
	}
	if v4[0] == 169 && v4[1] == 254 {
		return true
	}
	return false
}

func lanIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "localhost"
	}
	var lan, anyIP string
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		ip := ipnet.IP.To4()
		if ip == nil {
			continue
		}
		if anyIP == "" {
			anyIP = ip.String()
		}
		if isLANIP(ip) && lan == "" {
			lan = ip.String()
		}
	}
	if lan != "" {
		return lan
	}
	if anyIP != "" {
		return anyIP
	}
	return "localhost"
}

func generateCrudPromptText(db *sql.DB, schema string) (string, error) {
	if schema == "" {
		schema = "public"
	}
	tables, err := neon.ListTables(db, schema)
	if err != nil {
		return "", err
	}
	fks, err := neon.ListForeignKeys(db, schema)
	if err != nil {
		return "", err
	}

	children := map[string]map[string]bool{}
	parents := map[string]map[string]bool{}
	for _, fk := range fks {
		if children[fk.ParentTable] == nil {
			children[fk.ParentTable] = map[string]bool{}
		}
		children[fk.ParentTable][fk.ChildTable] = true
		if parents[fk.ChildTable] == nil {
			parents[fk.ChildTable] = map[string]bool{}
		}
		parents[fk.ChildTable][fk.ParentTable] = true
	}

	var b strings.Builder
	b.WriteString("You are an expert full-stack developer. Generate a Go backend with REST API endpoints and separate CRUD pages (list, create, edit, delete) for each table in the schema below.\n")
	b.WriteString("For a parent table that has one-to-many children, include management of its child records on the same or linked pages.\n")
	b.WriteString("Use the columns and relationships below. Add validation, loading states, and clear error messages.\n")
	b.WriteString("Backend requirements: use Go (net/http or gin), PostgreSQL via database/sql, expose CRUD API, and keep handlers testable.\n\n")
	fmt.Fprintf(&b, "Schema: %s\n\n", schema)

	for _, t := range tables {
		cols, err := neon.ListColumnDetails(db, schema, t)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "Table: %s\n", t)
		b.WriteString("Columns:\n")
		for _, c := range cols {
			extra := ""
			if c.IsPK {
				extra += " (primary key)"
			}
			if c.Nullable {
				extra += " (nullable)"
			}
			fmt.Fprintf(&b, "  - %s: %s%s\n", c.Name, c.DataType, extra)
		}
		if ch := children[t]; len(ch) > 0 {
			names := make([]string, 0, len(ch))
			for name := range ch {
				names = append(names, name)
			}
			fmt.Fprintf(&b, "One-to-many children: %s\n", strings.Join(names, ", "))
		}
		if ps := parents[t]; len(ps) > 0 {
			names := make([]string, 0, len(ps))
			for name := range ps {
				names = append(names, name)
			}
			fmt.Fprintf(&b, "Foreign keys to: %s\n", strings.Join(names, ", "))
		}
		b.WriteString("\n")
	}

	b.WriteString("Backend API access:\n")
	ip := lanIP()
	b.WriteString("- Start server: nino-cli serve --port 8080\n")
	fmt.Fprintf(&b, "- Dashboard: http://%s:8080/\n", ip)
	fmt.Fprintf(&b, "- Endpoint: POST http://%s:8080/crud\n", ip)
	b.WriteString("- Request body JSON: {\"schema\":\"public\", \"table\":\"<table>\", \"action\":\"list|get|create|update|delete\", \"id\":<id>, \"data\":{...}, \"limit\":100}\n")
	b.WriteString("- Use this single API for all CRUD operations in the generated pages.\n\n")
	b.WriteString("Output: Go backend (handlers, routes, models) plus one page per table, plus nested management for each one-to-many relation.\n")
	return b.String(), nil
}
