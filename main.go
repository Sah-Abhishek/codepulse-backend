package main

import (
	"fmt"
	"log"
	"os"

	"codepulse-backend/config"
	"codepulse-backend/db"
	"codepulse-backend/handlers"
	"codepulse-backend/router"
	"codepulse-backend/services"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "server", "s":
		runServer()
	case "rebuild":
		runRebuild()
	case "version", "v":
		fmt.Println("codepulse v0.3.0")
	case "help", "h":
		printUsage()
	default:
		fmt.Fprint(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Codepulse
		Usage: Codepulse <command>
		
		Commands:
			server, s  Start the HTTP server 
			rebuild    Recompute sessions from the heart beat
			version, V   Print version
			help, h      Show help

		Environment:
			DATABASE_URL									posgres connection string (required)
			PORT 													Server port (default: 7890)
		MAX_GAP_SECONDS Idle 						threshold (default: 120)
			HEARTBEAT_INTERVAL_SECONDS 		Credit per beat (default: 10)
		`)
}

func runServer() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	gormDB, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	sessionSvc := services.NewSessionService(gormDB, cfg.MaxGap, cfg.HeartbeatInterval)
	statsSvc := services.NewStatsService(gormDB)
	h := handlers.New(sessionSvc, statsSvc)

	r := router.Setup(gormDB, h)

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Codepulse listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server: %v", err)
	}
}

func runRebuild() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config: %v", err)
	}

	gormDB, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	sessionSvc := services.NewSessionService(gormDB, cfg.MaxGap, cfg.HeartbeatInterval)
	if err := sessionSvc.RebuildAll(); err != nil {
		log.Fatalf("rebuild: %v", err)
	}
}
