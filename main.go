package main

import (
	"context"
	"fmt"
	"os"

	"github.com/echristophe/md2g/cmd"
)

// OAuth2 credentials. Populated at build time via -ldflags, with env var fallback:
//
//	go build -ldflags "-X main.clientID=xxx -X main.clientSecret=yyy"
//
// The ldflags -X flag requires plain string variables (zero value); env vars
// are resolved at runtime so the two mechanisms do not conflict.
var (
	clientID     string
	clientSecret string
)

func main() {
	// Fall back to environment variables if not set via ldflags.
	if clientID == "" {
		clientID = os.Getenv("MD2G_CLIENT_ID")
	}
	if clientSecret == "" {
		clientSecret = os.Getenv("MD2G_CLIENT_SECRET")
	}

	const usage = "usage: md2g <command> [flags]\n\nCommands:\n  sync  Upload .md files to Google Drive"

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "sync":
		if err := cmd.RunSync(context.Background(), os.Args[2:], clientID, clientSecret); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s\n", os.Args[1], usage)
		os.Exit(1)
	}
}
