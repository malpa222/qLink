package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"

	relate "github.com/relatedb/relate/clients/go"
)

const overview = `MATCH (a:ADR) OPTIONAL MATCH (a)-[r]->(b:ADR)
RETURN a.name AS decision, type(r) AS relationship, b.name AS target
ORDER BY decision, relationship, target LIMIT 100`

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: inspect <graph-directory>")
	}
	if err := inspect(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func inspect(path string) error {
	db, err := relate.OpenReadOnly(path)
	if err != nil {
		return err
	}
	defer db.Close()
	conn, err := db.Connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := display(conn, overview); err != nil {
		return err
	}

	in, err := os.Stdin.Stat()
	if err != nil {
		return err
	}
	interactive := in.Mode()&os.ModeCharDevice != 0
	if interactive {
		fmt.Fprintln(os.Stderr, "Read-only Cypher, one query per line. Type .quit to exit.")
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		if interactive {
			fmt.Fprint(os.Stderr, "adr> ")
		}
		if !scanner.Scan() {
			return scanner.Err()
		}
		query := strings.TrimSpace(scanner.Text())
		switch query {
		case "":
			continue
		case ".quit":
			return nil
		}
		if err := display(conn, query); err != nil {
			if !interactive {
				return err
			}
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func display(conn *relate.Connection, query string) error {
	result, err := conn.Query(query)
	if err != nil {
		return err
	}
	out := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	if _, err := fmt.Fprintln(out, strings.Join(result.Columns, "\t")); err != nil {
		return err
	}
	for _, row := range result.Rows {
		for i, value := range row {
			if i > 0 {
				if _, err := fmt.Fprint(out, "\t"); err != nil {
					return err
				}
			}
			if value != nil {
				if _, err := fmt.Fprint(out, value); err != nil {
					return err
				}
			}
		}
		if _, err := fmt.Fprintln(out); err != nil {
			return err
		}
	}
	return out.Flush()
}
