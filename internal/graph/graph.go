package graph

import (
	"fmt"
	"path/filepath"

	"github.com/relatedb/relate/clients/go"
)

func Init(adrDir string) error {
	db, err := open(adrDir)
	if err != nil {
		return err
	}
	db.Close()
	return nil
}

func Record(adrDir, filename, title string) error {
	db, err := open(adrDir)
	if err != nil {
		return err
	}
	defer db.Close()

	conn, err := db.Connect()
	if err != nil {
		return fmt.Errorf("connect to ADR graph: %w", err)
	}
	defer conn.Close()

	_, err = conn.QueryParams(`MERGE (adr:ADR {filename: $filename}) SET adr.title = $title`, map[string]any{
		"filename": filename,
		"title":    title,
	})
	if err != nil {
		return fmt.Errorf("record ADR in graph: %w", err)
	}
	return nil
}

func open(adrDir string) (*relate.Database, error) {
	db, err := relate.Open(filepath.Join(adrDir, ".open-adr.rl"))
	if err != nil {
		return nil, fmt.Errorf("open ADR graph: %w", err)
	}
	return db, nil
}
