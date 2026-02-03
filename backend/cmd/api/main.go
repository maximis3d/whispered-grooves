package main

import (
	"log"

	"github.com/maximis3d/whispered-grooves/internal/config"
	"github.com/maximis3d/whispered-grooves/internal/db"
	"github.com/maximis3d/whispered-grooves/internal/server"
)

func main() {
	cfg := config.Load()

	dbConn, err := db.Connect(cfg.DatabaseUrl)

	if err != nil {
		log.Fatal("failed to conenct to database: ", err)
	}

	defer dbConn.Close()

	log.Printf("we are so connected baby! starting API (%s) on %s\n", cfg.Env, cfg.Port)

	srv := server.New(dbConn)

	if err := srv.Start(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
