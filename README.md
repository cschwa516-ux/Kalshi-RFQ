# kalshi-rfq

A command-line tool for the [Kalshi RFQ (Request for Quote) API](https://docs.kalshi.com/getting_started/rfqs).

RFQs let a requester solicit negotiated quotes on a specific market and size
— including combo/multivariate markets — outside the public order book.
Execution follows a two-step lock: the requester **accepts** the
best-priced quote, the quoting maker **confirms** it, and only then does the
trade execute. Quote notifications normally arrive over the communications
WebSocket channel rather than the order book channel.

This tool covers the full RFQ and Quote lifecycle over REST:

| Command | API operation |
|---|---|
| `create-rfq` | `POST /communications/rfqs` |
| `list-rfqs` | `GET /communications/rfqs` |
| `get-rfq` | `GET /communications/rfqs/{id}` |
| `cancel-rfq` | `DELETE /communications/rfqs/{id}` |
| `create-quote` | `POST /communications/quotes` |
| `list-quotes` | `GET /communications/quotes` |
| `get-quote` | `GET /communications/quotes/{id}` |
| `accept-quote` | `PUT /communications/quotes/{id}/accept` |
| `confirm-quote` | `PUT /communications/quotes/{id}/confirm` |
| `cancel-quote` | `DELETE /communications/quotes/{id}` |
| `demo` | Guided walkthrough: create an RFQ, check for quotes, cancel it |

It's built on [aptvantage/kalshi-rest-go](https://github.com/aptvantage/kalshi-rest-go),
a Go client generated from Kalshi's OpenAPI spec, which handles RSA-PSS
request signing.

## Prerequisites

- Go 1.26.2+ (older toolchains are fetched automatically via `GOTOOLCHAIN=auto`)
- A Kalshi API key (demo or production) — generate one from your Kalshi
  account settings, which gives you a key ID and an RSA private key.

## Setup

```bash
git clone https://github.com/cschwa516-ux/kalshi-rfq.git
cd kalshi-rfq
go mod download
```

Configure credentials:

```bash
export KALSHI_KEY_ID="your-api-key-id"
export KALSHI_KEY_FILE="/path/to/your/private-key.pem"

# Alternatively, inline the PEM key:
export KALSHI_PRIVATE_KEY="-----BEGIN RSA PRIVATE KEY-----
...
-----END RSA PRIVATE KEY-----"
```

By default the tool targets Kalshi's demo environment
(`https://demo-api.kalshi.co`). Set `KALSHI_ENV=prod` to hit the live
exchange (`https://api.elections.kalshi.com`) instead.

## Usage

```bash
go run . <command> [flags]
```

Run `go run .` with no arguments for the full command list, or
`go run . <command> -h` for a command's flags.

### Guided demo

Create an RFQ on a market, check for any incoming quotes, then cancel it —
a full round trip that's safe to run solo (no counterparty required):

```bash
go run . demo -ticker KXSOME-MARKET-TICKER -contracts 5
```

Find a ticker at [kalshi.com](https://kalshi.com) — for example, a soccer
match's Draw market.

### Requesting a quote

```bash
# Request a quote for 10 contracts
go run . create-rfq -ticker KXSOME-MARKET-TICKER -contracts 10

# ...or by target cost instead of contract count
go run . create-rfq -ticker KXSOME-MARKET-TICKER -target-cost 25.00

go run . list-rfqs -market KXSOME-MARKET-TICKER
go run . get-rfq -id <rfq-id>
go run . cancel-rfq -id <rfq-id>
```

### Responding with / acting on a quote

```bash
# As a market maker, quote on someone else's RFQ
go run . create-quote -rfq <rfq-id> -yes-bid 0.56 -no-bid 0.42

go run . list-quotes -rfq <rfq-id>
go run . get-quote -id <quote-id>

# As the RFQ creator, accept the best quote — this starts the confirm window
go run . accept-quote -id <quote-id> -side yes

# The quoting maker confirms to execute the trade
go run . confirm-quote -id <quote-id>

# Either party can cancel their own quote before it's accepted/confirmed
go run . cancel-quote -id <quote-id>
```

## Development

```bash
go build ./...
go vet ./...
go test ./...
```
