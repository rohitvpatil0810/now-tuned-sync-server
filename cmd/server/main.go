package main

import (
	"log"
	"net/http"
	"os"

	"github.com/rohitvpatil0810/now-tuned-sync-server/internal/auth"
	"github.com/rohitvpatil0810/now-tuned-sync-server/internal/handler"
	"github.com/rohitvpatil0810/now-tuned-sync-server/internal/store"
	"github.com/rs/cors"
)

func main() {
	mux := http.NewServeMux()

	store := store.NewPartitionedMusicState()
	musicStateHandler := handler.NewMusicStateHandler(store)

	// Write endpoints require "Authorization: Bearer <token>" with a token
	// from SYNC_WRITE_TOKENS (comma-separated, one per device, e.g. Chrome
	// extension and Android). Fail closed if none are configured.
	writeTokens := auth.ParseTokens(os.Getenv("SYNC_WRITE_TOKENS"))
	if len(writeTokens) == 0 {
		log.Fatal("SYNC_WRITE_TOKENS environment variable is not set; refusing to start without write authentication")
	}
	log.Printf("write authentication enabled for %d token(s)", len(writeTokens))

	c := cors.AllowAll()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Println("now-tuned-sync-server listening on", addr)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello From now-tuned-sync-server"))
	})

	// Writes (POST/DELETE) require a bearer token; reads stay public.
	mux.Handle("/music-state", auth.RequireTokens(http.HandlerFunc(musicStateHandler.UpdateMusicState), writeTokens))
	mux.HandleFunc("/music-state/winner", musicStateHandler.GetWinnerMusicState)
	mux.HandleFunc("/music-state/winner/ws", musicStateHandler.WinnerWebSocket)
	mux.Handle("/music-state/delete", auth.RequireTokens(http.HandlerFunc(musicStateHandler.DeleteMusicState), writeTokens))

	if err := http.ListenAndServe(addr, c.Handler(mux)); err != nil {
		log.Fatal(err)
	}
}
