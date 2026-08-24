package main

import (
	"flag"
	"log"

	"lineuav/internal/app"
	"lineuav/internal/console"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	data := flag.String("data", "data", "data directory")
	demo := flag.Bool("demo", true, "seed demo data on first start")
	flag.Parse()

	a, err := app.New(*data)
	if err != nil {
		log.Fatalf("init app: %v", err)
	}
	if *demo {
		if err := a.SeedDemo(); err != nil {
			log.Printf("seed demo: %v", err)
		}
	}
	srv := console.NewServer(a)
	log.Printf("LineUAV console listening on %s (data=%s)", *addr, *data)
	if err := srv.ListenAndServe(*addr); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
