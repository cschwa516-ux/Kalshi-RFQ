package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/aptvantage/kalshi-rest-go/kalshi"
)

// runCreateRFQ implements: kalshi-rfq create-rfq -ticker T [-contracts N] [-target-cost D] [-rest-remainder] [-replace-existing]
func runCreateRFQ(baseURL string, args []string) error {
	fs := flag.NewFlagSet("create-rfq", flag.ExitOnError)
	ticker := fs.String("ticker", "", "market ticker to request a quote on (required)")
	contracts := fs.Int("contracts", 0, "number of contracts (whole contracts only)")
	targetCost := fs.String("target-cost", "", "target cost in dollars, e.g. \"12.50\" (alternative to -contracts)")
	restRemainder := fs.Bool("rest-remainder", false, "rest any unfilled remainder after execution")
	replaceExisting := fs.Bool("replace-existing", false, "delete this member's existing RFQs on this market first")
	subaccount := fs.Int("subaccount", -1, "subaccount number (0 for primary, 1-32 for subaccounts); omit for default")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *ticker == "" {
		return fmt.Errorf("-ticker is required")
	}
	if *contracts == 0 && *targetCost == "" {
		return fmt.Errorf("one of -contracts or -target-cost is required")
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	body := kalshi.CreateRFQRequest{
		MarketTicker:    *ticker,
		RestRemainder:   *restRemainder,
		ReplaceExisting: replaceExisting,
	}
	if *contracts != 0 {
		body.Contracts = contracts
	}
	if *targetCost != "" {
		body.TargetCostDollars = targetCost
	}
	if *subaccount >= 0 {
		body.Subaccount = subaccount
	}

	resp, err := client.CreateRFQWithResponse(context.Background(), body)
	if err != nil {
		return fmt.Errorf("CreateRFQ request: %w", err)
	}
	if resp.StatusCode() != 201 {
		return fmt.Errorf("CreateRFQ HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	printJSON("Created RFQ", resp.JSON201)
	return nil
}

// runListRFQs implements: kalshi-rfq list-rfqs [-market T] [-status open|closed] [-limit N]
func runListRFQs(baseURL string, args []string) error {
	fs := flag.NewFlagSet("list-rfqs", flag.ExitOnError)
	market := fs.String("market", "", "filter by market ticker")
	status := fs.String("status", "", "filter by RFQ status (e.g. open, closed)")
	limit := fs.Int("limit", 0, "max results per page (default 100)")
	cursor := fs.String("cursor", "", "pagination cursor from a previous response")
	if err := fs.Parse(args); err != nil {
		return err
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	params := &kalshi.GetRFQsParams{}
	if *market != "" {
		params.MarketTicker = market
	}
	if *status != "" {
		params.Status = status
	}
	if *limit > 0 {
		l := int32(*limit)
		params.Limit = &l
	}
	if *cursor != "" {
		params.Cursor = cursor
	}

	resp, err := client.GetRFQsWithResponse(context.Background(), params)
	if err != nil {
		return fmt.Errorf("GetRFQs request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("GetRFQs HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	printJSON("RFQs", resp.JSON200)
	return nil
}

// runGetRFQ implements: kalshi-rfq get-rfq -id ID
func runGetRFQ(baseURL string, args []string) error {
	fs := flag.NewFlagSet("get-rfq", flag.ExitOnError)
	id := fs.String("id", "", "RFQ ID (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id == "" {
		return fmt.Errorf("-id is required")
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	resp, err := client.GetRFQWithResponse(context.Background(), *id)
	if err != nil {
		return fmt.Errorf("GetRFQ request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("GetRFQ HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	printJSON("RFQ", resp.JSON200)
	return nil
}

// runCancelRFQ implements: kalshi-rfq cancel-rfq -id ID
func runCancelRFQ(baseURL string, args []string) error {
	fs := flag.NewFlagSet("cancel-rfq", flag.ExitOnError)
	id := fs.String("id", "", "RFQ ID (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id == "" {
		return fmt.Errorf("-id is required")
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	resp, err := client.DeleteRFQWithResponse(context.Background(), *id)
	if err != nil {
		return fmt.Errorf("DeleteRFQ request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("DeleteRFQ HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	fmt.Printf("RFQ %s cancelled\n", *id)
	return nil
}
