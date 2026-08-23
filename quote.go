package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/aptvantage/kalshi-rest-go/kalshi"
)

// runCreateQuote implements:
//
//	kalshi-rfq create-quote -rfq ID [-yes-bid D] [-no-bid D] [-rest-remainder]
//
// At least one of -yes-bid / -no-bid must be set; the other defaults to "0"
// (decline that side). yes_bid + no_bid must not exceed $1.00.
func runCreateQuote(baseURL string, args []string) error {
	fs := flag.NewFlagSet("create-quote", flag.ExitOnError)
	rfqID := fs.String("rfq", "", "RFQ ID to quote on (required)")
	yesBid := fs.String("yes-bid", "0", "price per YES contract in dollars, e.g. \"0.56\" (\"0\" declines this side)")
	noBid := fs.String("no-bid", "0", "price per NO contract in dollars, e.g. \"0.44\" (\"0\" declines this side)")
	restRemainder := fs.Bool("rest-remainder", false, "rest the remainder of the quote after execution")
	subaccount := fs.Int("subaccount", -1, "subaccount number (0 for primary, 1-32 for subaccounts); omit for default")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rfqID == "" {
		return fmt.Errorf("-rfq is required")
	}
	if *yesBid == "0" && *noBid == "0" {
		return fmt.Errorf("at least one of -yes-bid or -no-bid must be non-zero")
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	body := kalshi.CreateQuoteRequest{
		RfqId:         *rfqID,
		YesBid:        *yesBid,
		NoBid:         *noBid,
		RestRemainder: *restRemainder,
	}
	if *subaccount >= 0 {
		body.Subaccount = subaccount
	}

	resp, err := client.CreateQuoteWithResponse(context.Background(), body)
	if err != nil {
		return fmt.Errorf("CreateQuote request: %w", err)
	}
	if resp.StatusCode() != 201 {
		return fmt.Errorf("CreateQuote HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	printJSON("Created quote", resp.JSON201)
	return nil
}

// runListQuotes implements:
//
//	kalshi-rfq list-quotes [-rfq ID] [-market T] [-status S] [-limit N]
func runListQuotes(baseURL string, args []string) error {
	fs := flag.NewFlagSet("list-quotes", flag.ExitOnError)
	rfqID := fs.String("rfq", "", "filter by RFQ ID")
	market := fs.String("market", "", "filter by market ticker")
	status := fs.String("status", "", "filter by quote status")
	limit := fs.Int("limit", 0, "max results per page (default 500)")
	cursor := fs.String("cursor", "", "pagination cursor from a previous response")
	if err := fs.Parse(args); err != nil {
		return err
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	params := &kalshi.GetQuotesParams{}
	if *rfqID != "" {
		params.RfqId = rfqID
	}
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

	resp, err := client.GetQuotesWithResponse(context.Background(), params)
	if err != nil {
		return fmt.Errorf("GetQuotes request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("GetQuotes HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	printJSON("Quotes", resp.JSON200)
	return nil
}

// runGetQuote implements: kalshi-rfq get-quote -id ID
func runGetQuote(baseURL string, args []string) error {
	fs := flag.NewFlagSet("get-quote", flag.ExitOnError)
	id := fs.String("id", "", "quote ID (required)")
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

	resp, err := client.GetQuoteWithResponse(context.Background(), *id)
	if err != nil {
		return fmt.Errorf("GetQuote request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("GetQuote HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	printJSON("Quote", resp.JSON200)
	return nil
}

// runAcceptQuote implements: kalshi-rfq accept-quote -id ID -side yes|no
//
// Accepting starts the confirmation window: the quoting maker must confirm
// (see confirm-quote) before the trade executes. Only the RFQ creator may
// accept a quote on their own RFQ.
func runAcceptQuote(baseURL string, args []string) error {
	fs := flag.NewFlagSet("accept-quote", flag.ExitOnError)
	id := fs.String("id", "", "quote ID (required)")
	side := fs.String("side", "", "side to accept: yes or no (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id == "" {
		return fmt.Errorf("-id is required")
	}
	if *side != "yes" && *side != "no" {
		return fmt.Errorf("-side must be \"yes\" or \"no\"")
	}

	client, err := newAuthClient(baseURL)
	if err != nil {
		return err
	}

	body := kalshi.AcceptQuoteRequest{
		AcceptedSide: kalshi.AcceptQuoteRequestAcceptedSide(*side),
	}

	resp, err := client.AcceptQuoteWithResponse(context.Background(), *id, body)
	if err != nil {
		return fmt.Errorf("AcceptQuote request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("AcceptQuote HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	fmt.Printf("Quote %s accepted on the %s side — waiting on the maker to confirm\n", *id, *side)
	return nil
}

// runConfirmQuote implements: kalshi-rfq confirm-quote -id ID
//
// Called by the quoting maker after their quote has been accepted. Once
// confirmed, neither party can withdraw and the trade executes.
func runConfirmQuote(baseURL string, args []string) error {
	fs := flag.NewFlagSet("confirm-quote", flag.ExitOnError)
	id := fs.String("id", "", "quote ID (required)")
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

	resp, err := client.ConfirmQuoteWithResponse(context.Background(), *id, kalshi.EmptyResponse{})
	if err != nil {
		return fmt.Errorf("ConfirmQuote request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("ConfirmQuote HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	fmt.Printf("Quote %s confirmed — trade executed\n", *id)
	return nil
}

// runCancelQuote implements: kalshi-rfq cancel-quote -id ID
func runCancelQuote(baseURL string, args []string) error {
	fs := flag.NewFlagSet("cancel-quote", flag.ExitOnError)
	id := fs.String("id", "", "quote ID (required)")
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

	resp, err := client.DeleteQuoteWithResponse(context.Background(), *id)
	if err != nil {
		return fmt.Errorf("DeleteQuote request: %w", err)
	}
	if resp.StatusCode() != 200 {
		return fmt.Errorf("DeleteQuote HTTP %d: %s", resp.StatusCode(), resp.Body)
	}

	fmt.Printf("Quote %s cancelled\n", *id)
	return nil
}
