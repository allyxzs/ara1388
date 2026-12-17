package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func title(lang string) string {
	switch lang {
	case "pt":
		return "Explorador de Cidades Históricas"
	case "es":
		return "Explorador de Ciudades Históricas"
	default:
		return "Historic Cities Explorer"
	}
}
func printResult(r Result) {
	for _, it := range r.Items {
		fmt.Printf("- %-20s curiosity %5.1f %-10s %s\n", it.Name, it.Score, it.Level, it.Detail)
	}
	fmt.Printf("%d landmarks · %d connections · route %s (%.1f)\n",
		r.Summary.Places, r.Summary.Connections, strings.Join(r.Route, " → "), r.Summary.RouteLength)
}
func main() {
	raw := os.Args[1:]
	lang := "en"
	var args []string
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" && i+1 < len(raw) {
			lang = raw[i+1]
			i++
		} else {
			args = append(args, raw[i])
		}
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1388 [--lang en|pt|es] demo|explore <file.json>|grafico [path]|serve|--version")
		os.Exit(2)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1388 1.0.0")
	case "demo":
		fmt.Printf("ARA 1388 — %s (demo, 2026-12-17)\n", title(lang))
		printResult(Demo())
	case "explore":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1388 explore <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		res, err := Explore(in.Places)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		fmt.Printf("ARA 1388 — %s\n", title(lang))
		printResult(res)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(2)
			}
			fmt.Println("grafico written to", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := Serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1388 [--lang en|pt|es] demo|explore <file.json>|grafico [path]|serve|--version")
		os.Exit(2)
	}
}
