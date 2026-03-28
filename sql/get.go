package sql

import (
	"fmt"
	"log/slog"
	"os"
)

var queries = map[string]string{}

func Read(name string) ([]byte, error) {
	path := fmt.Sprintf("./query/%s.sql", name)
	if res, ok := queries[path]; ok {
		return []byte(res), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		slog.Error("failed to get sql file", "err", err, "w", "sql.Read", "path", path)
		return nil, err // Returns the "no such file or directory" error natively
	}

	queries[path] = string(b)
	return b, nil
}
