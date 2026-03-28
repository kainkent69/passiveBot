package main

import (
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/kainkent69/passiveBot/logger"
	"github.com/kainkent69/passiveBot/server"
	"github.com/kainkent69/passiveBot/src/setup"
)

const unit int64 = 10000

func init() {
	url := os.Getenv("DB_URL")
	isTest := os.Getenv("TEST")
	slog.Debug("isTEST", "isTest", isTest)
	if isTest != "" {
		slog.Debug("it is test")
		if err := godotenv.Load(); err != nil {
			slog.Error("failed to load .env")
			log.Fatal("failed to get env")
		}
		url = os.Getenv("DB_TEST_URL")
	}

	slog.Info("url", "url", url)
	setup.ConnectDb(url)
	time.Sleep(5)

}

func main() {
	server.Serve()
	// packet.InitMaster(20, 20000*unit, 15000*unit, 3000)
	//
	// tick := time.NewTicker(time.Second * 5)
	// for range tick.C {
	// 	slog.Error("tick: requesting for funding")
	// 	packet.Request(10, time.Second*3)
	// }
}
