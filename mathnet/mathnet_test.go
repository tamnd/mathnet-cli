package mathnet_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/mathnet-cli/mathnet"
)

const testJSON = `{
  "rows": [
    {"row_idx": 0, "row": {
      "id": "0dzm", "problem_markdown": "Find all integers x such that x^2 = 4.",
      "country": "Slovenia", "competition": "Slovenija 2008",
      "language": "English", "problem_type": "answer only", "final_answer": "±2"
    }, "truncated_cells": []},
    {"row_idx": 1, "row": {
      "id": "0etj", "problem_markdown": "Prove that sqrt(2) is irrational.",
      "country": "South Africa", "competition": "SAMF 2010",
      "language": "English", "problem_type": "proof", "final_answer": ""
    }, "truncated_cells": []}
  ],
  "num_rows_total": 27817
}`

func newTestServer(t *testing.T, body string) (*httptest.Server, mathnet.Config) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	cfg := mathnet.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	return srv, cfg
}

func TestList(t *testing.T) {
	_, cfg := newTestServer(t, testJSON)
	client := mathnet.NewClient(cfg)

	problems, total, err := client.List(context.Background(), 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if total != 27817 {
		t.Errorf("total = %d, want 27817", total)
	}
	if len(problems) != 2 {
		t.Fatalf("len(problems) = %d, want 2", len(problems))
	}
	p := problems[0]
	if p.ID != "0dzm" {
		t.Errorf("ID = %q, want %q", p.ID, "0dzm")
	}
	if p.Country != "Slovenia" {
		t.Errorf("Country = %q, want %q", p.Country, "Slovenia")
	}
	if p.Rank != 1 {
		t.Errorf("Rank = %d, want 1", p.Rank)
	}
}

func TestListLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		length := r.URL.Query().Get("length")
		if length != "1" {
			t.Errorf("length param = %q, want %q", length, "1")
		}
		// return only one row to simulate server honoring limit
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"rows":[{"row_idx":0,"row":{"id":"0dzm","problem_markdown":"Find all integers x such that x^2 = 4.","country":"Slovenia","competition":"Slovenija 2008","language":"English","problem_type":"answer only","final_answer":"±2"},"truncated_cells":[]}],"num_rows_total":27817}`))
	}))
	defer srv.Close()

	cfg := mathnet.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	client := mathnet.NewClient(cfg)

	problems, _, err := client.List(context.Background(), 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 {
		t.Errorf("len(problems) = %d, want 1", len(problems))
	}
}

func TestListOffset(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		offset := r.URL.Query().Get("offset")
		if offset != "100" {
			t.Errorf("offset param = %q, want %q", offset, "100")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"rows":[{"row_idx":100,"row":{"id":"abcd","problem_markdown":"Problem text here.","country":"Germany","competition":"IMO 2020","language":"English","problem_type":"proof","final_answer":""},"truncated_cells":[]}],"num_rows_total":27817}`))
	}))
	defer srv.Close()

	cfg := mathnet.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	client := mathnet.NewClient(cfg)

	problems, _, err := client.List(context.Background(), 100, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 {
		t.Fatalf("len(problems) = %d, want 1", len(problems))
	}
	if problems[0].Rank != 101 {
		t.Errorf("Rank = %d, want 101", problems[0].Rank)
	}
}
