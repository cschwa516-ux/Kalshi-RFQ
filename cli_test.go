package main

import "testing"

// These exercise the flag-validation paths that return before any network
// call is made, so they run without Kalshi credentials.

func TestRunCreateRFQRequiresTicker(t *testing.T) {
	if err := runCreateRFQ(demoBase, []string{"-contracts", "1"}); err == nil {
		t.Fatal("expected error when -ticker is missing")
	}
}

func TestRunCreateRFQRequiresSizeParam(t *testing.T) {
	if err := runCreateRFQ(demoBase, []string{"-ticker", "SOME-TICKER"}); err == nil {
		t.Fatal("expected error when neither -contracts nor -target-cost is set")
	}
}

func TestRunCreateQuoteRequiresRFQ(t *testing.T) {
	if err := runCreateQuote(demoBase, []string{"-yes-bid", "0.50"}); err == nil {
		t.Fatal("expected error when -rfq is missing")
	}
}

func TestRunCreateQuoteRequiresABid(t *testing.T) {
	if err := runCreateQuote(demoBase, []string{"-rfq", "rfq123"}); err == nil {
		t.Fatal("expected error when both -yes-bid and -no-bid are zero")
	}
}

func TestRunGetRFQRequiresID(t *testing.T) {
	if err := runGetRFQ(demoBase, nil); err == nil {
		t.Fatal("expected error when -id is missing")
	}
}

func TestRunCancelRFQRequiresID(t *testing.T) {
	if err := runCancelRFQ(demoBase, nil); err == nil {
		t.Fatal("expected error when -id is missing")
	}
}

func TestRunAcceptQuoteRequiresValidSide(t *testing.T) {
	if err := runAcceptQuote(demoBase, []string{"-id", "quote123", "-side", "maybe"}); err == nil {
		t.Fatal("expected error for an invalid -side value")
	}
}

func TestRunDemoRequiresTicker(t *testing.T) {
	if err := runDemo(demoBase, nil); err == nil {
		t.Fatal("expected error when -ticker is missing")
	}
}
