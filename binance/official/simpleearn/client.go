// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// Package simpleearn adapts the official Binance SimpleEarn client.
package simpleearn

import (
	restapi "github.com/binance/binance-connector-go/clients/simpleearn/src/restapi"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official SimpleEarn REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.SimpleEarnRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}
