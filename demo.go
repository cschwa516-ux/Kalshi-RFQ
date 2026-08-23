package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/aptvantage/kalshi-rest-go/kalshi"
)

// runDemo implements: kalshi-rfq demo -ticker T [-contracts N]
//
// It walks through a full, solo-safe RFQ lifecycle:
//  1. Create an RFQ on the given market.
//  2. Check whether any market makers have quoted on it yet.
//  3. Cancel the RFQ, leaving no open state behind.
//
// A real quote/accept/confirm round trip needs a second party — a market
// maker responding on the other side — so this walkthrough stops short of
// that. To watch quotes arrive live, subscribe to the communications
// WebSocket channel instead of polling GetQuotes (see
// https://docs.kalshi.com/getting_started/rfqs). Once you have a quote ID,
// drive the rest of the lifecycle with `accept-quote` and `confirm-quote`.
func runDemo(baseURL string, args []string) error {
	fs := flag.NewFlagSet("demo", flag.ExitOnError)
	ticker := fs.String("ticker", "", "market ticker to request a quote on (required)\n"+
		"find one at kalshi.com — e.g. a soccer match's Draw market")
	contracts := fs.Int("contracts", 1, "number of contracts to request")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *ticker == "" {
		return fmt.Errorf("-ticker is required (e.g. a soccer match's Draw market ticker from kalshi.com)")
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	ctx := context.Background()

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Step 1 — Create an RFQ for %d contract(s) on %s\n", *contracts, *ticker)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	createResp, err := client.CreateRFQWithResponse(ctx, kalshi.CreateRFQRequest{
		MarketTicker: *ticker,
		Contracts:    contracts,
	})
	if err != nil {
		return fmt.Errorf("CreateRFQ request: %w", err)
	}
	if createResp.StatusCode() != 201 {
		return fmt.Errorf("CreateRFQ HTTP %d: %s", createResp.StatusCode(), createResp.Body)
	}
	rfqID := createResp.JSON201.Id
	fmt.Printf("RFQ created → ID: %s\n", rfqID)

	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("Step 2 — Check for quotes from market makers")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	quotesResp, err := client.GetQuotesWithResponse(ctx, &kalshi.GetQuotesParams{RfqId: &rfqID})
	if err != nil {
		return fmt.Errorf("GetQuotes request: %w", err)
	}
	if quotesResp.StatusCode() != 200 {
		return fmt.Errorf("GetQuotes HTTP %d: %s", quotesResp.StatusCode(), quotesResp.Body)
	}
	quotes := quotesResp.JSON200.Quotes
	if len(quotes) == 0 {
		fmt.Println("No quotes yet — market makers typically respond over the communications")
		fmt.Println("WebSocket channel rather than instantly. Re-run `list-quotes -rfq " + rfqID + "`")
		fmt.Println("later to check again, or `accept-quote` / `confirm-quote` once one arrives.")
	} else {
		printJSON("Quotes", quotes)
	}

	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Step 3 — Cancel RFQ %s\n", rfqID)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	cancelResp, err := client.DeleteRFQWithResponse(ctx, rfqID)
	if err != nil {
		return fmt.Errorf("DeleteRFQ request: %w", err)
	}
	if cancelResp.StatusCode() != 200 {
		return fmt.Errorf("DeleteRFQ HTTP %d: %s", cancelResp.StatusCode(), cancelResp.Body)
	}

	fmt.Printf("\n✓ RFQ %s created and cancelled successfully\n", rfqID)
	return nil
}
