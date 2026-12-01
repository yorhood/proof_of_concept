// Application de test du PoC : une petite API HTTP en bibliothèque standard
// (aucune dépendance externe) pour que les 4 images embarquent EXACTEMENT
// le même binaire.
//
// Endpoints :
//   /health    -> sonde de démarrage / liveness
//   /whoami    -> uid/gid du process (root ou non-root ?)
//   /tz        -> charge un fuseau horaire (nécessite tzdata dans l'image)
//   /outbound  -> requête HTTPS sortante (nécessite les certificats CA)
//
// Mode sonde : `/server -healthcheck` (utile sans curl/shell dans scratch).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

var startedAt = time.Now()

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func runHealthcheck(addr string) int {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		port = "8080"
	}
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func main() {
	healthcheck := flag.Bool("healthcheck", false, "sonde locale (exit 0 si /health répond 200)")
	flag.Parse()

	addr := getenv("ADDR", ":8080")
	if *healthcheck {
		os.Exit(runHealthcheck(addr))
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":    "ok",
			"uptime_ms": time.Since(startedAt).Milliseconds(),
		})
	})

	mux.HandleFunc("/whoami", func(w http.ResponseWriter, r *http.Request) {
		host, _ := os.Hostname()
		writeJSON(w, http.StatusOK, map[string]any{
			"uid":      os.Getuid(),
			"gid":      os.Getgid(),
			"hostname": host,
			"go":       runtime.Version(),
			"os_arch":  runtime.GOOS + "/" + runtime.GOARCH,
		})
	})

	mux.HandleFunc("/tz", func(w http.ResponseWriter, r *http.Request) {
		name := getenv("TZ_TEST", "Africa/Lome")
		loc, err := time.LoadLocation(name)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "tz": name, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tz": name, "now": time.Now().In(loc).Format(time.RFC3339)})
	})

	mux.HandleFunc("/outbound", func(w http.ResponseWriter, r *http.Request) {
		url := getenv("OUTBOUND_URL", "https://example.com")
		c := http.Client{Timeout: 5 * time.Second}
		resp, err := c.Head(url)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "url": url, "error": err.Error()})
			return
		}
		defer resp.Body.Close()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "url": url, "status": resp.StatusCode})
	})

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	log.Printf("poc-app: écoute sur %s (uid=%d, %s)", addr, os.Getuid(), runtime.Version())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
