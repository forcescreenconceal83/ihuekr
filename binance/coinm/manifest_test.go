// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package coinm_test

import (
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/coinm"
	"github.com/sleep-go/coin-go/binance/internal/derivtest"
)

func TestRESTManifest(t *testing.T) {
	c := binance.NewClient("fixture", "not-a-key", "https://example.invalid")
	derivtest.Check(t, "coinm", coinm.NewClient(c), c)
}
