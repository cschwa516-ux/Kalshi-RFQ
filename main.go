// Command kalshi-rfq is a CLI tool for the Kalshi RFQ (Request for Quote) API.
//
// RFQs let a requester solicit negotiated quotes on a specific market and
// size — including combo markets — outside the public order book. Execution
// follows a two-step lock: the requester accepts a quote, then the quoting
// maker confirms it; only then does the trade execute. See
// https://docs.kalshi.com/getting_started/rfqs for the full spec.
//
// Authentication uses RSA-PSS signing via environment variables:
//
//	KALSHI_KEY_ID      — your Kalshi API key ID
//	KALSHI_KEY_FILE    — path to your RSA private key PEM file
//	KALSHI_PRIVATE_KEY — PEM string of the key (alternative to KALSHI_KEY_FILE)
//
// By default the tool targets the Kalshi demo environment.
// Set KALSHI_ENV=prod to run against the live exchange.
//
// Usage:
//
//	kalshi-rfq <command> [flags]
//
// Run `kalshi-rfq` with no arguments for the full command list.
package main

import (
	"fmt"
	"os"

	"github.com/aptvantage/kalshi-rest-go/auth"
	"github.com/aptvantage/kalshi-rest-go/kalshi"
)

const (
	prodBase = "https://api.elections.kalshi.com/trade-api/v2"
	demoBase = "https://demo-api.kalshi.co/trade-api/v2"
)

type command struct {
	name string
	desc string
	run  func(baseURL string, args []string) error
}

var commands []command

func init() {
	commands = []command{
		{"demo", "Guided walkthrough: create an RFQ, check for quotes, then cancel it", runDemo},
		{"create-rfq", "Create a new RFQ", runCreateRFQ},
		{"list-rfqs", "List RFQs", runListRFQs},
		{"get-rfq", "Get a single RFQ by ID", runGetRFQ},
		{"cancel-rfq", "Cancel (delete) an open RFQ", runCancelRFQ},
		{"create-quote", "Submit a quote in response to an RFQ", runCreateQuote},
		{"list-quotes", "List quotes", runListQuotes},
		{"get-quote", "Get a single quote by ID", runGetQuote},
		{"accept-quote", "Accept a quote (starts the confirmation window)", runAcceptQuote},
		{"confirm-quote", "Confirm an accepted quote (executes the trade)", runConfirmQuote},
		{"cancel-quote", "Cancel (delete) your own quote", runCancelQuote},
	}
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	baseURL := demoBase
	if os.Getenv("KALSHI_ENV") == "prod" {
		baseURL = prodBase
	}

	name := os.Args[1]
	for _, c := range commands {
		if c.name == name {
			if err := c.run(baseURL, os.Args[2:]); err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
				os.Exit(1)
			}
			return
		}
	}

	if name == "-h" || name == "--help" || name == "help" {
		printUsage()
		return
	}

	fmt.Fprintf(os.Stderr, "unknown command %q\n\n", name)
	printUsage()
	os.Exit(1)
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "kalshi-rfq — CLI for the Kalshi RFQ API")
	fmt.Fprintln(os.Stderr, "\nUsage:\n  kalshi-rfq <command> [flags]")
	fmt.Fprintln(os.Stderr, "\nCommands:")
	for _, c := range commands {
		fmt.Fprintf(os.Stderr, "  %-14s %s\n", c.name, c.desc)
	}
	fmt.Fprintln(os.Stderr, "\nRun 'kalshi-rfq <command> -h' for flags on a specific command.")
	fmt.Fprintln(os.Stderr, "\nEnvironment:")
	fmt.Fprintln(os.Stderr, "  KALSHI_KEY_ID       API key ID (required for authenticated commands)")
	fmt.Fprintln(os.Stderr, "  KALSHI_KEY_FILE     path to RSA private key PEM file")
	fmt.Fprintln(os.Stderr, "  KALSHI_PRIVATE_KEY  PEM-encoded RSA private key (alternative to KALSHI_KEY_FILE)")
	fmt.Fprintln(os.Stderr, "  KALSHI_ENV          'prod' for the live exchange (default: demo)")
}

// newAuthClient builds an RSA-PSS-authenticated Kalshi client from
// KALSHI_KEY_ID plus either KALSHI_PRIVATE_KEY or KALSHI_KEY_FILE.
func newAuthClient(baseURL string) (*kalshi.ClientWithResponses, error) {
	keyID := os.Getenv("KALSHI_KEY_ID")
	if keyID == "" {
		return nil, fmt.Errorf("KALSHI_KEY_ID must be set")
	}

	var (
		signer *auth.Signer
		err    error
	)
	if keyPEM := os.Getenv("KALSHI_PRIVATE_KEY"); keyPEM != "" {
		signer, err = auth.NewSignerFromPEM(keyID, []byte(keyPEM))
	} else if keyFile := os.Getenv("KALSHI_KEY_FILE"); keyFile != "" {
		signer, err = auth.NewSignerFromFile(keyID, keyFile)
	} else {
		return nil, fmt.Errorf("KALSHI_KEY_FILE or KALSHI_PRIVATE_KEY must be set")
	}
	if err != nil {
		return nil, fmt.Errorf("load signing key: %w", err)
	}

	return kalshi.NewClientWithResponses(baseURL, kalshi.WithHTTPClient(auth.NewClient(signer)))
}
