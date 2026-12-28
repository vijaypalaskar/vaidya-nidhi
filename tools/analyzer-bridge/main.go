// Zero-dependency TCP/HL7 Edge Analyzer Bridge for Mindray / Sysmex / Erba lab analyzers.
// Listens for raw HL7 v2 / ASTM frames on TCP_ADDR and forwards them to Vaidya Nidhi API.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
)

func main() {
	listenAddr := env("TCP_ADDR", ":5100")
	apiURL := env("VAIDYA_API_URL", "http://localhost:8091/api/clinical/diagnostics/analyzer-ingest")
	token := os.Getenv("VAIDYA_API_TOKEN")
	protocol := env("ANALYZER_PROTOCOL", "HL7")

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("listen %s: %v", listenAddr, err)
	}
	log.Printf("Vaidya Nidhi Analyzer Bridge listening on %s -> %s", listenAddr, apiURL)
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleConn(conn, apiURL, token, protocol)
	}
}

func handleConn(conn net.Conn, apiURL, token, protocol string) {
	defer conn.Close()
	var buf strings.Builder
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		line := strings.Trim(sc.Text(), "\x0b\x1c\r")
		if line != "" {
			buf.WriteString(line + "\n")
		}
	}
	payload := strings.TrimSpace(buf.String())
	if payload == "" {
		return
	}
	body, _ := json.Marshal(map[string]string{
		"protocol": protocol,
		"payload":  payload,
	})
	req, err := http.NewRequest(http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("forward error: %v", err)
		return
	}
	_ = resp.Body.Close()
	log.Printf("forwarded %d bytes -> HTTP %d", len(payload), resp.StatusCode)
}

func env(k, fb string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fb
}
