package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoSortedAndRoute(t *testing.T) {
	r := Demo()
	if len(r.Items) != 6 || len(r.Route) != 6 {
		t.Fatalf("items/route = %d/%d", len(r.Items), len(r.Route))
	}
	for i := 1; i < len(r.Items); i++ {
		if r.Items[i-1].Score < r.Items[i].Score {
			t.Fatal("not sorted desc")
		}
	}
	if r.Route[0] != r.Items[0].Name {
		t.Fatal("route must start at most curious")
	}
	if r.Summary.Connections == 0 || r.Summary.RouteLength <= 0 {
		t.Fatal("connections/route length")
	}
}
func TestRarityBoostsUniqueTheme(t *testing.T) {
	r, err := Explore([]Place{
		{Name: "A", Century: 18, Theme: "trade", X: 10, Y: 10},
		{Name: "B", Century: 18, Theme: "trade", X: 14, Y: 12},
		{Name: "C", Century: 18, Theme: "sea", X: 12, Y: 11},
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Items[0].Name != "C" {
		t.Fatalf("unique theme should lead, got %s", r.Items[0].Name)
	}
}
func TestLevels(t *testing.T) {
	if level(65) != "hidden_gem" || level(45) != "notable" || level(44) != "classic" {
		t.Fatal("levels")
	}
}
func TestValidation(t *testing.T) {
	if _, err := Explore(nil); err == nil {
		t.Fatal("empty must fail")
	}
	if _, err := Explore([]Place{{Name: "A", Century: 18, Theme: "x", X: 101, Y: 1}}); err == nil {
		t.Fatal("x>100 must fail")
	}
	if _, err := Explore([]Place{{Name: "A", Century: 22, Theme: "x", X: 1, Y: 1}}); err == nil {
		t.Fatal("century>21 must fail")
	}
}
func TestConnectionsSameTheme(t *testing.T) {
	r, _ := Explore([]Place{
		{Name: "A", Century: 18, Theme: "trade", X: 0, Y: 0},
		{Name: "B", Century: 18, Theme: "trade", X: 100, Y: 100},
		{Name: "C", Century: 18, Theme: "sea", X: 100, Y: 0},
	})
	found := false
	for _, c := range r.Connections {
		if c == [2]string{"A", "B"} {
			found = true
		}
	}
	if !found {
		t.Fatal("same-theme far pair must connect")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "<svg") {
		t.Fatal("grafico")
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, k := range []string{"title", "subtitle", "hero", "ranking", "try", "tryhint", "run", "score", "ok", "err", "hidden_gem", "notable", "classic", "visit_early", "follow_theme", "read_plaque", "photo_detail", "ask_local", "start_here", "limits"} {
		if strings.Count(Page, "\""+k+"\":") < 3 {
			t.Fatalf("key %s not in 3 languages", k)
		}
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1388-lang", "document.documentElement.lang"} {
		if !strings.Contains(Page, s) {
			t.Fatalf("page missing %s", s)
		}
	}
}
func TestReadmesLink(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("en links")
	}
	if !strings.Contains(string(pt), "assets/demo.gif") || !strings.Contains(string(es), "assets/demo.gif") {
		t.Fatal("demo.gif in readmes")
	}
}
