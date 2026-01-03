package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"up-sync/internal/config"
	"up-sync/internal/diff"
	"up-sync/internal/mbox"
)

func main() {
	var (
		configPath string
		inPath     string
		outPath    string
		dryRun     bool
	)
	flag.StringVar(&configPath, "config", "upstream-map.yml", "config file path")
	flag.StringVar(&inPath, "in", "", "input mbox file (required)")
	flag.StringVar(&outPath, "out", "", "output mbox file (default stdout)")
	flag.BoolVar(&dryRun, "dry-run", false, "log changes but do not write output")
	flag.Parse()

	if inPath == "" {
		log.Fatal("-in is required")
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	inFile, err := os.Open(inPath)
	if err != nil {
		log.Fatalf("open input: %v", err)
	}
	defer inFile.Close()

	msgs, err := mbox.ReadAll(inFile)
	if err != nil {
		log.Fatalf("read mbox: %v", err)
	}

	var outMsgs []*mbox.Message
	for _, m := range msgs {
		newDiff, dropped, err := diff.RewriteDiff(m.Diff, cfg)
		if err != nil {
			log.Fatalf("rewrite diff: %v", err)
		}
		if dropped {
			log.Printf("dropping patch with subject %q (no applicable hunks)", m.Header.Get("Subject"))
			continue
		}
		if dryRun {
			log.Printf("processed patch %q", m.Header.Get("Subject"))
			continue
		}
		m.Diff = newDiff
		outMsgs = append(outMsgs, m)
	}

	if dryRun {
		return
	}

	var out *os.File
	if outPath == "" {
		out = os.Stdout
	} else {
		out, err = os.Create(outPath)
		if err != nil {
			log.Fatalf("create output: %v", err)
		}
		defer out.Close()
	}

	if err := mbox.WriteAll(out, outMsgs); err != nil {
		log.Fatalf("write mbox: %v", err)
	}

	fmt.Fprintf(os.Stderr, "rewrote %d patches\n", len(outMsgs))
}
