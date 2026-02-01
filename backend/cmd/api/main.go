package main

import (
	"log"

	"github.com/maximis3d/whispered-grooves/internal/config"
	"github.com/maximis3d/whispered-grooves/internal/server"
)

func main() {
	cfg := config.Load()

	log.Printf("starting API (%s) on %s\n", cfg.Env, cfg.Port)

	srv := server.New()

	if err := srv.Start(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
