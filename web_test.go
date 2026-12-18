package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler(19920)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	json.Unmarshal(rec.Body.Bytes(), &health)
	if health["agente"] != "ara1992" || health["porta"] != float64(19920) {
		t.Fatalf("health = %v", health)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "beef stew") {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body)
	}
}

func TestPostConvert(t *testing.T) {
	h := handler(19920)
	body := strings.NewReader(`{"food":"soup","conventional_minutes":60,"target":"slow_high","altitude_m":0,"natural_release":true}`)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/convert", body))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "120-180") {
		t.Fatalf("post = %d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/convert", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad post code = %d", rec.Code)
	}
}

func TestTrilingualPage(t *testing.T) {
	m := regexp.MustCompile(`const I18N = (\{.*\});`).FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatal("I18N not found")
	}
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &i18n); err != nil {
		t.Fatal(err)
	}
	if len(i18n) != 3 {
		t.Fatalf("languages = %d", len(i18n))
	}
	for _, lang := range []string{"pt", "es"} {
		if len(i18n[lang]) != len(i18n["en"]) {
			t.Fatalf("%s keys %d != en %d", lang, len(i18n[lang]), len(i18n["en"]))
		}
		for k := range i18n["en"] {
			if _, ok := i18n[lang][k]; !ok {
				t.Fatalf("%s missing key %s", lang, k)
			}
		}
	}
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(paginaHTML, token) {
			t.Fatalf("page missing %s", token)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing link %s", name, other)
			}
		}
	}
}
