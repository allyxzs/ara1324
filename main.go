
// main.go — CLI of ARA 1324 Old Photography Atelier (Ateliê de Fotografia Antiga).
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const help = `ARA 1324 · Old Photography Atelier
Creates projects inspired by old photography — local and private.
Usage:
  ./bin/ara1324 demo [--json] [--lang en|pt|es]
  ./bin/ara1324 plan exemplo/projeto.json [--json]
  ./bin/ara1324 grafico [out.svg]
  ./bin/ara1324 serve [--porta 13240]
  ./bin/ara1324 --version
Input JSON: {"theme":"...","process":"cyanotype|pinhole|gelatin-silver|albumen|instant",
  "sessions":4,"prints":12,"budget":300}
`

func run(args []string) error {
	var clean []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" { i++; continue }
		clean = append(clean, args[i])
	}
	cmd := "help"
	var rest []string
	if len(clean) > 0 { cmd, rest = clean[0], clean[1:] }
	hasJSON := false
	for _, x := range rest { if x == "--json" { hasJSON = true } }
	switch cmd {
	case "--version", "-v":
		fmt.Println("ara1324 " + Versao)
	case "help", "--help":
		fmt.Print(help)
	case "demo":
		if hasJSON { enc, _ := json.MarshalIndent(Demo(), "", "  "); fmt.Println(string(enc)) } else { fmt.Print(DemoText()) }
	case "plan":
		if len(rest) == 0 { return fmt.Errorf("plan needs a JSON file") }
		data, err := os.ReadFile(rest[0])
		if err != nil { return err }
		var in PlanInput
		if err := json.Unmarshal(data, &in); err != nil { return fmt.Errorf("invalid JSON: %w", err) }
		plan, err := MakePlan(in)
		if err != nil { return err }
		if hasJSON { enc, _ := json.MarshalIndent(plan, "", "  "); fmt.Println(string(enc)) } else {
			fmt.Println(strings.Join(plan.Summary, "\n"))
		}
	case "grafico":
		svg := ChartSVG()
		if len(rest) > 0 { return os.WriteFile(rest[0], []byte(svg), 0o644) }
		fmt.Print(svg)
	case "serve":
		port := PortaPadrao
		for i, x := range rest {
			if x == "--porta" && i+1 < len(rest) { port, _ = strconv.Atoi(rest[i+1]) }
		}
		return Serve(port)
	default:
		return fmt.Errorf("unknown command: %s\n%s", cmd, help)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
