
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDemoDeterministicAndWithinBudget(t *testing.T) {
	a, b := Demo(), Demo()
	if a.Costs["total"] != b.Costs["total"] || !a.Within { t.Fatalf("demo not deterministic/within: %+v", a.Costs) }
	if a.Costs["total"] != 83.4 { t.Fatalf("expected total 83.4, got %v", a.Costs["total"]) }
	if len(a.Schedule) != 6 { t.Fatalf("expected 6 schedule weeks, got %d", len(a.Schedule)) }
}
func TestOverBudgetWarns(t *testing.T) {
	p, err := MakePlan(PlanInput{Theme: "x", Process: "gelatin-silver", Sessions: 10, Prints: 100, Budget: 100})
	if err != nil { t.Fatal(err) }
	if p.Within || !strings.Contains(strings.Join(p.Summary, " "), "OVER budget") { t.Fatal("expected over-budget warning") }
}
func TestAllProcessesPlan(t *testing.T) {
	for key := range Processes {
		p, err := MakePlan(PlanInput{Theme: "t", Process: key, Sessions: 2, Prints: 5, Budget: 10000})
		if err != nil || len(p.Materials) == 0 || p.Safety == "" { t.Fatalf("%s: %v", key, err) }
	}
}
func TestInvalidInputs(t *testing.T) {
	for _, in := range []PlanInput{
		{Theme: "t", Process: "daguerreotype", Sessions: 1, Prints: 1, Budget: 10},
		{Theme: "", Process: "cyanotype", Sessions: 1, Prints: 1, Budget: 10},
		{Theme: "t", Process: "cyanotype", Sessions: 0, Prints: 1, Budget: 10},
		{Theme: "t", Process: "cyanotype", Sessions: 1, Prints: 0, Budget: 10},
		{Theme: "t", Process: "cyanotype", Sessions: 1, Prints: 1, Budget: 0},
	} {
		if _, err := MakePlan(in); err == nil { t.Fatalf("expected error for %+v", in) }
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "Budget") { t.Fatal("chart") }
}
func i18nData(t *testing.T) map[string]map[string]string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<script id="i18n-data" type="application/json">(.*?)</script>`).FindStringSubmatch(PaginaHTML)
	if m == nil { t.Fatal("i18n JSON not embedded") }
	var data map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &data); err != nil { t.Fatal(err) }
	return data
}
func TestI18nSameKeysNonEmpty(t *testing.T) {
	data := i18nData(t)
	keys := func(lang string) []string {
		var ks []string
		for k, v := range data[lang] {
			if strings.TrimSpace(v) == "" { t.Fatalf("empty %s.%s", lang, k) }
			ks = append(ks, k)
		}
		sort.Strings(ks); return ks
	}
	en := keys("en")
	if strings.Join(keys("pt"), ",") != strings.Join(en, ",") { t.Fatal("pt keys differ") }
	if strings.Join(keys("es"), ",") != strings.Join(en, ",") { t.Fatal("es keys differ") }
}
func TestPageSelectorDefaultLocalStorageNoExternal(t *testing.T) {
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(PaginaHTML, `data-lang="`+l+`"`) { t.Fatalf("selector %s", l) }
	}
	if !strings.Contains(PaginaHTML, `localStorage.getItem("ara1324-lang") || "en"`) { t.Fatal("EN default") }
	if !strings.Contains(PaginaHTML, `localStorage.setItem("ara1324-lang"`) { t.Fatal("saved preference") }
	if !strings.Contains(PaginaHTML, `<html lang="en">`) { t.Fatal("html lang") }
	if regexp.MustCompile(`https?://`).MatchString(PaginaHTML) { t.Fatal("external resource") }
}
func TestReadmesLinkEachOther(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil { t.Fatalf("%s missing", f) }
		head := string(data[:min(600, len(data))])
		for _, other := range files {
			if other != f && !strings.Contains(head, other) { t.Fatalf("%s -> %s", f, other) }
		}
		if !strings.Contains(string(data), "assets/demo.gif") { t.Fatalf("%s demo.gif", f) }
	}
}
func TestHTTPAPI(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil { t.Fatal(err) }
	var health map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&health); resp.Body.Close()
	if health["agente"] != "ara1324" || health["porta"] != float64(13240) || health["ok"] != true {
		t.Fatalf("health %+v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo Plan
	_ = json.NewDecoder(resp.Body).Decode(&demo); resp.Body.Close()
	if demo.Costs["total"] != 83.4 { t.Fatalf("demo total %v", demo.Costs) }
	resp, _ = http.Post(srv.URL+"/api/plan", "application/json",
		strings.NewReader(`{"theme":"t","process":"pinhole","sessions":2,"prints":4,"budget":200}`))
	if resp.StatusCode != 200 { t.Fatalf("plan status %d", resp.StatusCode) }
	resp.Body.Close()
	resp, _ = http.Post(srv.URL+"/api/plan", "application/json", strings.NewReader("{nope"))
	if resp.StatusCode != 400 { t.Fatalf("bad status %d", resp.StatusCode) }
	resp.Body.Close()
	resp, _ = http.Get(srv.URL + "/")
	body := make([]byte, 4096); n, _ := resp.Body.Read(body); resp.Body.Close()
	if !strings.Contains(string(body[:n]), "ARA 1324") { t.Fatal("home") }
}
