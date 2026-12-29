package graph

import (
	"fmt"
	"os"

	relate "github.com/relatedb/relate/clients/go"
)

const path = "docs/adr"

func Init() error {
	info, err := os.Stat(path)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", path)
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return err
	}

	constraint := `CREATE CONSTRAINT adr_name FOR (a:ADR) REQUIRE a.name IS UNIQUE`
	if _, err = Execute(constraint, nil); err != nil {
		return err
	}

	index := "CREATE FULLTEXT INDEX adr_search IF NOT EXISTS\n" +
		"FOR (a:ADR) ON EACH [a.title, a.context, a.decision]\n" +
		"OPTIONS { indexConfig: { `fulltext.analyzer`: 'standard-folding' } }"
	if _, err = Execute(index, nil); err != nil {
		return err
	}

	return nil
}

func Execute(query string, params *map[string]any) (res *relate.Result, err error) {
	db, err := open()
	if err != nil {
		return res, err
	}
	defer db.Close()

	conn, err := db.Connect()
	if err != nil {
		return res, err
	}
	defer conn.Close()

	if params != nil {
		res, err = conn.QueryParams(query, *params)
	} else {
		res, err = conn.Query(query)
	}

	return res, err
}

func open() (*relate.Database, error) {
	if err := os.Setenv("RELATE_SNAPSHOT_FORMAT", "markdown"); err != nil {
		return nil, err
	}

	if err := os.Setenv("RELATE_MARKDOWN_BODY_PROPERTIES", "title,context,decision,consequences"); err != nil {
		return nil, err
	}

	if db, err := relate.Open(path); err != nil {
		return nil, err
	} else {
		return db, nil
	}
}

func DecodeList(value any) []string {
	items, _ := value.([]any)
	list := make([]string, len(items))

	for i, item := range items {
		val, _ := item.(string)
		list[i] = val
	}

	return list
}
