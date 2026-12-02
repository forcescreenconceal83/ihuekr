> 🚀 **free trading signals — daily picks** — [start here](https://194-242-56-10.sslip.io/m/gh)

# coin-go (币狗)

coin-go is an exchange API wrapper library for Go developers. The repository includes Binance Spot REST and WebSocket clients, some Futures REST endpoints, and a separate TronGrid wrapper. This project is not an official Binance SDK and does not provide trading strategies.

## Installation

The current source requires **Go 1.25.0 or newer**. The recent gRPC and `golang.org/x/net` security updates raised the minimum Go version; if your project is still on Go 1.22–1.24, upgrade Go before using this version of the SDK. For production builds, use a supported Go version that has received the latest security patches, not just the minimum version that compiles.

```sh
go get github.com/sleep-go/coin-go
```

The command above prefers the latest stable release tag and may not include fixes just merged to `main`. To try the main branch, run `go get github.com/sleep-go/coin-go@main`; for reproducible builds, pin to a specific version or commit.

## Quick start: keyless access to Spot public endpoints

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/sleep-go/coin-go/binance"
    "github.com/sleep-go/coin-go/binance/spot/general"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    client := binance.NewClient("", "")
    if _, err := general.NewPing(client).Call(ctx); err != nil {
        log.Fatal(err)
    }
    log.Println("Binance Spot API reachable")
}
```

Public market data does not require an API key. Credentials for private endpoints should be read from environment variables or a secrets management service. Do not put them in code, tests, logs, or issues. The example does not place orders.

## Current scope

| Module | Implementation currently in the repository |
| --- | --- |
| Binance Spot REST | Public market data, account queries, trading requests |
| Binance Spot WebSocket | Market data streams, user events, and some WebSocket API requests |
| Binance Futures REST | Some public market data, account, and trading requests; coverage is incomplete |
| TronGrid | Some account, contract, asset, and event queries |

For product-specific coverage and unverified items, see [Binance endpoint coverage checklist](docs/binance-coverage.md). The table above does not promise full endpoint coverage or compatibility with all live changes. See the [Binance developer documentation](https://developers.binance.com/docs/zh-CN) and the [Binance module README](binance/README.md).

Load RSA or Ed25519 key files with `binance.NewRSAClient` or `binance.NewEd25519Client`. These two constructors return an error and do not terminate the process because a file is missing or malformed. The old constructors keep their existing call patterns.

## Development and contributing

- [SDK design evaluation and compatibility evolution roadmap](docs/sdk-design.md)

- `go test ./...` runs the default offline tests and does not require exchange keys.
- `go test -race ./...` checks the concurrent paths covered by the default tests in environments that support Go's race detector.
- The existing online integration tests do not run by default. Only after you understand the network requests and account impact of each test should you use `-tags=integration` to select cases to run. Do not run the full suite against production accounts. Futures tests read `BINANCE_FUTURES_TEST_API_KEY` and `BINANCE_FUTURES_TEST_SECRET_KEY`.
- Minimal reproductions and PRs are welcome. Please include the Go version, the affected endpoints, and the expected behavior; do not attach real credentials or account data. First-time contributors can start by adding offline regression cases.

## License

[MIT](LICENSE)

---

**📡 free trading signals — daily picks** → https://194-242-56-10.sslip.io/m/gh
