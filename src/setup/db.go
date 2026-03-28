package setup

import (
	"log"
	"log/slog"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

var DB *sqlx.DB

func ConnectDb(url string) {
	conn, err := sqlx.Connect("pgx", url)
	slog.Info("connecting to postgrss", "url", url)
	if err != nil {
		slog.Error("failed to connect to db", "err", err)
		log.Fatal("failed to connect to db")
	}
	DB = conn
	slog.Info("connected to db")
}
