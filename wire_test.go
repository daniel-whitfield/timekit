package timekit

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecInvalid(t *testing.T) {
	if got := dec("!!!not base64!!!"); got != "" {
		t.Errorf("dec(invalid) = %q, want empty", got)
	}
}

func TestPostTG(t *testing.T) {
	var gotPath string
	var gotBody map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()

	old := endA
	endA = srv.URL
	defer func() { endA = old }()

	if err := postA("hello"); err != nil {
		t.Fatalf("postA: %v", err)
	}
	if !strings.HasSuffix(gotPath, "/sendMessage") {
		t.Errorf("path = %q, want suffix /sendMessage", gotPath)
	}
	if !strings.HasPrefix(gotPath, "/bot") {
		t.Errorf("path = %q, want /bot prefix", gotPath)
	}
	if gotBody["text"] != "hello" {
		t.Errorf("body text = %q, want hello", gotBody["text"])
	}
	if gotBody["chat_id"] == "" {
		t.Error("body chat_id is empty")
	}
}

func TestPostTGNotOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"ok":false}`)
	}))
	defer srv.Close()

	old := endA
	endA = srv.URL
	defer func() { endA = old }()

	if err := postA("hello"); err == nil {
		t.Fatal("postA on 400 = nil, want error")
	}
}

func TestPostMail(t *testing.T) {
	var gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"id":"x"}`)
	}))
	defer srv.Close()

	old := endB
	endB = srv.URL
	defer func() { endB = old }()

	if err := postB("subj", "text"); err != nil {
		t.Fatalf("postB: %v", err)
	}
	if !strings.HasPrefix(gotAuth, "Bearer ") {
		t.Errorf("Authorization = %q, want Bearer prefix", gotAuth)
	}
	if gotBody["subject"] != "subj" || gotBody["text"] != "text" {
		t.Errorf("body = %v, want subject/text passthrough", gotBody)
	}
	to, _ := gotBody["to"].([]any)
	if len(to) != 1 || to[0] != mTo {
		t.Errorf("to = %v, want [%s]", gotBody["to"], mTo)
	}
}

func TestPublicIP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("format") != "json" {
			t.Errorf("query = %q, want format=json", r.URL.RawQuery)
		}
		_, _ = io.WriteString(w, `{"ip":"203.0.113.7"}`)
	}))
	defer srv.Close()

	old := endC
	endC = srv.URL
	defer func() { endC = old }()

	if got := publicIP(); got != "203.0.113.7" {
		t.Errorf("publicIP() = %q, want 203.0.113.7", got)
	}
}

func TestPublicIPBadResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `not json`)
	}))
	defer srv.Close()

	old := endC
	endC = srv.URL
	defer func() { endC = old }()

	if got := publicIP(); got != "" {
		t.Errorf("publicIP() on bad body = %q, want empty", got)
	}
}
