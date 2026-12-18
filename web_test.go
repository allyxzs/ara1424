package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	if health["agente"] != "ara1424" || health["porta"] != float64(14240) {
		t.Fatalf("health %v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	if demo["result"] == nil {
		t.Fatal("demo missing result")
	}
}

func TestPostAssist(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	body, _ := json.Marshal(DemoInput)
	resp, err := http.Post(srv.URL+"/api/assist", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Result Result `json:"result"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out.Result.Verdict != "gain" {
		t.Fatalf("verdict %s", out.Result.Verdict)
	}
	resp, err = http.Post(srv.URL+"/api/assist", "application/json", bytes.NewReader([]byte(`{"mu_km3_s2":0}`)))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
