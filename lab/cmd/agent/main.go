package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"playground/lab/internal/brain"
)

func main() {
	// Pooled connections would be dead after a restore
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	b := brain.New(cmp.Or(os.Getenv("AGENT_MODEL"), "claude-opus-5-6"), cmp.Or(os.Getenv("AGENT_EFFORT"), "low"),
		option.WithHTTPClient(&http.Client{Transport: transport}))
	server := &http.Server{Addr: cmp.Or(os.Getenv("LISTEN"), ":80"), Handler: b.Handler(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
