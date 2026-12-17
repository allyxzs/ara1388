package main

import (
	"fmt"
	"math"
	"sort"
)

type Place struct {
	Name    string  `json:"name"`
	Century int     `json:"century"`
	Theme   string  `json:"theme"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
}
type Input struct {
	Places []Place `json:"places"`
}
type Item struct {
	Name    string   `json:"name"`
	Score   float64  `json:"score"`
	Level   string   `json:"level"`
	Detail  string   `json:"detail"`
	Actions []string `json:"actions"`
	X       float64  `json:"x"`
	Y       float64  `json:"y"`
	Theme   string   `json:"theme"`
	Century int      `json:"century"`
}
type Result struct {
	Items       []Item      `json:"items"`
	Connections [][2]string `json:"connections"`
	Route       []string    `json:"route"`
	Summary     Summary     `json:"summary"`
}
type Summary struct {
	Places      int     `json:"places"`
	Connections int     `json:"connections"`
	RouteLength float64 `json:"routeLength"`
	HiddenGems  int     `json:"hiddenGems"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }
func dist(p, q Place) float64  { return math.Hypot(p.X-q.X, p.Y-q.Y) }
func level(score float64) string {
	if score >= 65 {
		return "hidden_gem"
	}
	if score >= 45 {
		return "notable"
	}
	return "classic"
}

func Explore(places []Place) (Result, error) {
	if len(places) == 0 {
		return Result{}, fmt.Errorf("no places")
	}
	themeCount := map[string]int{}
	for _, p := range places {
		if p.Name == "" || p.Theme == "" {
			return Result{}, fmt.Errorf("place without name/theme")
		}
		if p.Century < 1 || p.Century > 21 || p.X < 0 || p.X > 100 || p.Y < 0 || p.Y > 100 {
			return Result{}, fmt.Errorf("invalid century/coordinates: %s", p.Name)
		}
		themeCount[p.Theme]++
	}
	n := len(places)
	items := make([]Item, 0, n)
	for i, p := range places {
		rarity := 100.0
		if n > 1 {
			rarity = 100 * (1 - float64(themeCount[p.Theme]-1)/float64(n-1))
		}
		age := float64(21-p.Century) / 20 * 100
		nearest := 60.0
		for j, q := range places {
			if i != j && dist(p, q) < nearest {
				nearest = dist(p, q)
			}
		}
		isolation := math.Min(nearest, 60) / 60 * 100
		score := round2(0.5*rarity + 0.3*age + 0.2*isolation)
		actions := []string{"read_plaque", "photo_detail"}
		if themeCount[p.Theme] > 1 {
			actions = append([]string{"follow_theme"}, actions...)
		}
		if score >= 65 {
			actions = append([]string{"visit_early", "ask_local"}, actions...)
		}
		if len(actions) > 3 {
			actions = actions[:3]
		}
		items = append(items, Item{Name: p.Name, Score: score, Level: level(score),
			Detail: fmt.Sprintf("%s · %dth c. · %.0f,%.0f", p.Theme, p.Century, p.X, p.Y),
			Actions: actions, X: p.X, Y: p.Y, Theme: p.Theme, Century: p.Century})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		return items[i].Name < items[j].Name
	})
	if len(items) > 0 {
		items[0].Actions = append([]string{"start_here"}, items[0].Actions...)
		if len(items[0].Actions) > 3 {
			items[0].Actions = items[0].Actions[:3]
		}
	}
	var conns [][2]string
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if dist(places[i], places[j]) <= 35 || places[i].Theme == places[j].Theme {
				conns = append(conns, [2]string{places[i].Name, places[j].Name})
			}
		}
	}
	if conns == nil {
		conns = [][2]string{}
	}
	// Greedy nearest-neighbor route from the most curious place.
	byName := map[string]Place{}
	for _, p := range places {
		byName[p.Name] = p
	}
	visited := map[string]bool{}
	route := []string{}
	routeLen := 0.0
	cur := byName[items[0].Name]
	for len(route) < n {
		route = append(route, cur.Name)
		visited[cur.Name] = true
		bestD := math.Inf(1)
		var next *Place
		for _, p := range places {
			if !visited[p.Name] && dist(cur, p) < bestD {
				bestD = dist(cur, p)
				pp := p
				next = &pp
			}
		}
		if next == nil {
			break
		}
		routeLen += bestD
		cur = *next
	}
	gems := 0
	for _, it := range items {
		if it.Level == "hidden_gem" {
			gems++
		}
	}
	return Result{Items: items, Connections: conns, Route: route,
		Summary: Summary{Places: n, Connections: len(conns), RouteLength: round2(routeLen), HiddenGems: gems}}, nil
}

func DemoPlaces() []Place {
	return []Place{
		{Name: "Old Customs House", Century: 18, Theme: "trade", X: 18, Y: 72},
		{Name: "Hilltop Chapel", Century: 17, Theme: "faith", X: 72, Y: 18},
		{Name: "Aqueduct Arches", Century: 18, Theme: "water", X: 44, Y: 40},
		{Name: "Foundry Chimney", Century: 19, Theme: "industry", X: 82, Y: 64},
		{Name: "Market Cross", Century: 18, Theme: "trade", X: 30, Y: 58},
		{Name: "Lighthouse Steps", Century: 19, Theme: "sea", X: 10, Y: 22},
	}
}
func Demo() Result {
	r, _ := Explore(DemoPlaces())
	return r
}
