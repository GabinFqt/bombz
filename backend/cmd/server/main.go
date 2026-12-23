// Command server runs Bombz.
//
//	PORT        port to listen on (default 5555)
//	STATIC_DIR  built web client (default ../web/dist)
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"bombs/internal/room"
	"bombs/internal/server"
)

func main() {
	static, err := server.Static(os.DirFS(cmp.Or(os.Getenv("STATIC_DIR"), "../web/dist")))
	if err != nil {
		log.Fatalf("web client: %v", err)
	}
	hub := room.NewHub()
	go hub.Run(nil)

	srv := &http.Server{
		Addr:              ":" + cmp.Or(os.Getenv("PORT"), "5555"),
		Handler:           server.New(hub, static),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Bombz listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
