// Command aieval compares candidate models on DEMO fixtures that mirror the
// assessment pipeline stages. It spends real API credits.
//
//	go run ./cmd/aieval smoke
//	go run ./cmd/aieval run [-models a,b] [-cases id,id] [-resume dir]
//	go run ./cmd/aieval regrade -dir eval/results/<run>   (no API calls)
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/config"
)

func main() {
	if err := config.LoadEnvFile(".env.local"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	client := ai.NewClient(os.Getenv("ANTHROPIC_API_KEY"), os.Getenv("OPENAI_API_KEY"))
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: aieval smoke | run [flags]")
		os.Exit(2)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "smoke":
		smoke(ctx, client)
	case "ideas-check":
		if err := ideasCheck(ctx, client, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "ideas-raw":
		if err := ideasRaw(ctx, client, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "ideas-ab":
		if err := ideasAB(ctx, client, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "ideas":
		if err := ideas(ctx, client, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "regrade":
		if err := regrade(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "run":
		if err := run(ctx, client, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command", os.Args[1])
		os.Exit(2)
	}
}
