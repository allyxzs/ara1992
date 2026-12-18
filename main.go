package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	args := []string{}
	raw := os.Args[1:]
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" {
			if i+1 >= len(raw) || (raw[i+1] != "en" && raw[i+1] != "pt" && raw[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "error: --lang must be en|pt|es")
				os.Exit(2)
			}
			i++
			continue
		}
		args = append(args, raw[i])
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	printResult := func(in Input) {
		res, err := convert(in)
		if err != nil {
			fail(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(res)
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1992 1.0.0")
	case "demo":
		printResult(demoInput())
	case "convert":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1992 convert <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fail(err)
		}
		printResult(in)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(graficoSVG()), 0o644); err != nil {
			fail(err)
		}
		fmt.Println(path)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1992 demo|convert <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		os.Exit(2)
	}
}
