package cryptopay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type checkoutTransport func(*http.Request) (*http.Response, error)

func (t checkoutTransport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }

func checkoutReply(body any) (*http.Response, error) {
	data, err := json.Marshal(body)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data))), Header: make(http.Header)}, err
}

const checkoutTestAddress = "0x1111111111111111111111111111111111111111"

func TestCheckoutNetworkRules(t *testing.T) {
	networks := CheckoutNetworks()
	require.Len(t, networks, 7)
	for _, network := range networks {
		require.NotEmpty(t, network.Contract)
		if network.Chain != CheckoutTRON {
			require.Positive(t, network.Confirmations)
			require.Positive(t, evmChainID(network.Chain))
			require.True(t, acceptUSDT(network.Chain, network.Contract, network.decimals))
		}
		_, err := CheckoutAddress(network.Chain, network.Contract)
		require.Error(t, err)
	}
	require.NotEmpty(t, tronHex(tronUSDT))

	// EIP-55 checksum verification: accept valid checksum, all-lower, all-upper; reject mixed-case typos.
	for _, valid := range []string{
		"0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed",
		"0xfB6916095ca1df60bB79Ce92cE3Ea74c37c5d359",
		strings.ToLower("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"),
		"0x" + strings.ToUpper("5aaeb6053f3e94c9b9a09f33669435e7ef1beaed"),
	} {
		got, err := CheckoutAddress(ChainEthereum, valid)
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(got, "0x"))
	}
	// Flipping one character's case must fail EIP-55 validation.
	_, err := CheckoutAddress(ChainEthereum, "0x5aaeb6053F3E94C9b9A09f33669435E7Ef1BeAed")
	require.Error(t, err)

	for _, raw := range []string{
		"http://rpc.example.com",
		"https://localhost",
		"https://[::1]/x",
		"https://127.0.0.1",
		"https://169.254.169.254",
		"https://user:pass@rpc.example.com",
		"https://rpc.example.com,https://other.example.com",
	} {
		_, err := NewCheckoutNode(ChainPolygon, checkoutTestAddress, raw, "")
		require.Error(t, err)
	}
	for _, raw := range []string{"0xdeadbeef", "0x" + strings.Repeat("0", 40), tronUSDT} {
		_, err := CheckoutAddress(ChainEthereum, raw)
		require.Error(t, err)
	}
	require.Equal(t, int64(2250012), checkoutMicros(big.NewInt(2250012000000000000), 18))
	require.Zero(t, checkoutMicros(big.NewInt(2250012000000000001), 18))
	require.Zero(t, checkoutMicros(new(big.Int).Lsh(big.NewInt(1), 160), 6))
}

func TestLocalUSDTCheckoutEVM(t *testing.T) {
	for _, mode := range []string{"verified", "wrong-chain", "failed", "different-log", "different-block", "unconfirmed", "wrong-value"} {
		t.Run(mode, func(t *testing.T) {
			n, err := NewCheckoutNode(ChainPolygon, checkoutTestAddress, "https://example.org/v2/test-only", "")
			require.NoError(t, err)
			hash := "0x" + strings.Repeat("e", 64)
			block := "0x" + strings.Repeat("a", 64)
			now := time.Now().Unix()
			log := map[string]any{
				"transactionHash": hash, "blockNumber": "0x64", "blockHash": block, "address": n.network.Contract, "logIndex": "0x1",
				"topics": []string{"0x" + tronTransferTopic, "0x" + strings.Repeat("0", 24) + strings.Repeat("2", 40), "0x" + strings.Repeat("0", 24) + strings.Repeat("1", 40)},
				"data":   fmt.Sprintf("0x%064x", 2250023),
			}
			n.client = &http.Client{Transport: checkoutTransport(func(r *http.Request) (*http.Response, error) {
				var call struct {
					Method string
					ID     int
					Params []any
				}
				if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
					return nil, err
				}
				var result any
				switch call.Method {
				case "eth_chainId":
					result = "0x89"
					if mode == "wrong-chain" {
						result = "0x1"
					}
				case "eth_blockNumber":
					result = "0x69"
				case "eth_getBlockByNumber":
					height, ok := call.Params[0].(string)
					if !ok {
						return nil, fmt.Errorf("invalid block number %v", call.Params[0])
					}
					if height == "latest" {
						height = "0x69"
					}
					if height == "safe" {
						height = "0x64"
						if mode == "unconfirmed" {
							height = "0x63"
						}
					}
					blockHash := block
					if mode == "different-block" {
						blockHash = "0x" + strings.Repeat("f", 64)
					}
					result = map[string]any{"number": height, "timestamp": fmt.Sprintf("0x%x", now), "hash": blockHash}
				case "eth_getLogs":
					result = []any{log}
				case "eth_getTransactionReceipt":
					status := "0x1"
					if mode == "failed" {
						status = "0x0"
					}
					logs := []any{log}
					if mode == "different-log" {
						logs = nil
					}
					result = map[string]any{"status": status, "blockNumber": "0x64", "transactionHash": hash, "blockHash": block, "logs": logs}
				default:
					return nil, fmt.Errorf("unexpected method %s", call.Method)
				}
				return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": result})
			})}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			batch, err := n.Scan(ctx, 100, time.Time{}, map[int64]bool{2250023: mode != "wrong-value"})
			switch mode {
			case "verified":
				require.NoError(t, err)
				require.Len(t, batch.Transfers, 1)
				require.Equal(t, int64(2250023), batch.Transfers[0].Micros)
				require.Equal(t, now, batch.Transfers[0].Time.Unix())
			case "unconfirmed", "wrong-value":
				require.NoError(t, err)
				require.Empty(t, batch.Transfers)
				if mode == "unconfirmed" {
					require.Zero(t, batch.Through)
				}
			default:
				require.Error(t, err)
			}
		})
	}
}

func TestLocalUSDTCheckoutBSCRequiresFinalized(t *testing.T) {
	for _, mode := range []string{"finalized-ok", "finalized-behind", "finalized-unsupported"} {
		t.Run(mode, func(t *testing.T) {
			n, err := NewCheckoutNode(ChainBSC, checkoutTestAddress, "https://bsc.example.org/rpc", "")
			require.NoError(t, err)
			hash := "0x" + strings.Repeat("c", 64)
			block := "0x" + strings.Repeat("b", 64)
			now := time.Now().Unix()
			// 2.250023 USDT in 18 decimals = 2250023 * 10^12
			amountWei := new(big.Int).Mul(big.NewInt(2250023), big.NewInt(1_000_000_000_000))
			log := map[string]any{
				"transactionHash": hash, "blockNumber": "0x64", "blockHash": block, "address": n.network.Contract, "logIndex": "0x0",
				"topics": []string{"0x" + tronTransferTopic, "0x" + strings.Repeat("0", 24) + strings.Repeat("2", 40), "0x" + strings.Repeat("0", 24) + strings.Repeat("1", 40)},
				"data":   fmt.Sprintf("0x%064x", amountWei),
			}
			n.client = &http.Client{Transport: checkoutTransport(func(r *http.Request) (*http.Response, error) {
				var call struct {
					Method string
					ID     int
					Params []any
				}
				if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
					return nil, err
				}
				switch call.Method {
				case "eth_chainId":
					return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": "0x38"})
				case "eth_blockNumber":
					return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": "0x67"})
				case "eth_getBlockByNumber":
					if len(call.Params) == 0 {
						return nil, fmt.Errorf("missing block tag")
					}
					tag, ok := call.Params[0].(string)
					if !ok {
						return nil, fmt.Errorf("invalid block tag type %T", call.Params[0])
					}
					if tag == "finalized" {
						if mode == "finalized-unsupported" {
							return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "error": map[string]any{"code": -32602, "message": "invalid tag"}})
						}
						height := "0x64"
						if mode == "finalized-behind" {
							height = "0x63"
						}
						return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": map[string]any{"number": height, "timestamp": fmt.Sprintf("0x%x", now), "hash": block}})
					}
					if tag == "latest" {
						tag = "0x67"
					}
					return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": map[string]any{"number": tag, "timestamp": fmt.Sprintf("0x%x", now), "hash": block}})
				case "eth_getLogs":
					return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": []any{log}})
				case "eth_getTransactionReceipt":
					return checkoutReply(map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": map[string]any{"status": "0x1", "blockNumber": "0x64", "transactionHash": hash, "blockHash": block, "logs": []any{log}}})
				default:
					return nil, fmt.Errorf("unexpected method %s", call.Method)
				}
			})}

			batch, err := n.Scan(t.Context(), 100, time.Time{}, map[int64]bool{2250023: true})
			switch mode {
			case "finalized-ok":
				require.NoError(t, err)
				require.Len(t, batch.Transfers, 1)
				require.Equal(t, int64(2250023), batch.Transfers[0].Micros)
			case "finalized-behind":
				require.NoError(t, err)
				require.Empty(t, batch.Transfers)
				require.Zero(t, batch.Through)
			case "finalized-unsupported":
				require.Error(t, err)
			}
		})
	}
}

func TestLocalUSDTAnonymousTronHonorsCancellationAndRateLimits(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, awaitAnonymousTron(ctx), context.Canceled)

	to := base58CheckEncode([]byte(strings.Repeat("a", 20)), 0x41)
	n, err := NewCheckoutNode(CheckoutTRON, to, "https://test.example.org/key-in-url", "test-pro-key")
	require.NoError(t, err)
	calls := 0
	n.client = &http.Client{Transport: checkoutTransport(func(_ *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusTooManyRequests, Body: io.NopCloser(strings.NewReader("rate limited"))}, nil
	})}
	b, err := n.Scan(t.Context(), 0, time.Time{}, nil)
	require.ErrorIs(t, err, errCheckoutNode)
	require.NotContains(t, err.Error(), "key-in-url")
	require.NotContains(t, err.Error(), "test-pro-key")
	require.Equal(t, 1, calls)
	require.Zero(t, b.Through)
}

func TestLocalUSDTCheckoutTron(t *testing.T) {
	to := base58CheckEncode([]byte(strings.Repeat("a", 20)), 0x41)
	n, err := NewCheckoutNode(CheckoutTRON, to, "https://test.example.org", "fake-key")
	require.NoError(t, err)
	now := time.Now().UnixMilli()
	hash := strings.Repeat("f", 64)
	for _, mode := range []string{"verified", "failed", "wrong-contract", "wrong-amount", "wrong-recipient", "wrong-genesis"} {
		t.Run(mode, func(t *testing.T) {
			n.client = &http.Client{Transport: checkoutTransport(func(r *http.Request) (*http.Response, error) {
				require.Equal(t, "fake-key", r.Header.Get("TRON-PRO-API-KEY"))
				require.Equal(t, "test.example.org", r.URL.Host)
				switch r.URL.Path {
				case "/walletsolidity/getblockbynum":
					genesis := tronGenesis
					if mode == "wrong-genesis" {
						genesis = "shasta"
					}
					return checkoutReply(map[string]string{"blockID": genesis})
				case "/walletsolidity/getnowblock":
					return checkoutReply(map[string]any{"block_header": map[string]any{"raw_data": map[string]int64{"number": 111, "timestamp": now}}})
				case "/v1/accounts/" + to + "/transactions/trc20":
					require.Equal(t, "true", r.URL.Query().Get("only_confirmed"))
					if r.URL.Query().Get("fingerprint") == "" {
						return checkoutReply(map[string]any{"success": true, "data": []any{}, "meta": map[string]any{"fingerprint": "next", "links": map[string]string{"next": "https://other.example.org/"}}})
					}
					return checkoutReply(map[string]any{"success": true, "data": []any{map[string]any{"transaction_id": hash, "to": to, "token_info": map[string]string{"address": tronUSDT}, "value": "2250001", "type": "Transfer"}}})
				case "/walletsolidity/gettransactioninfobyid":
					status, contract, amount, target := "SUCCESS", tronHex(tronUSDT), 2250001, tronHex(to)
					switch mode {
					case "failed":
						status = "REVERT"
					case "wrong-contract":
						contract = tronHex(to)
					case "wrong-amount":
						amount++
					case "wrong-recipient":
						target = tronHex(tronUSDT)
					}
					return checkoutReply(map[string]any{"id": hash, "receipt": map[string]string{"result": status}, "blockNumber": 110, "blockTimeStamp": now - 3000,
						"log": []any{map[string]any{"address": contract, "topics": []string{tronTransferTopic, strings.Repeat("2", 64), strings.Repeat("0", 24) + target}, "data": fmt.Sprintf("%064x", amount)}}})
				default:
					return nil, fmt.Errorf("unexpected path")
				}
			})}
			b, err := n.Scan(t.Context(), 1, time.Now().Add(-time.Minute), map[int64]bool{2250001: true})
			if mode == "verified" {
				require.NoError(t, err)
				require.Len(t, b.Transfers, 1)
				require.Equal(t, int64(2250001), b.Transfers[0].Micros)
			} else {
				require.Error(t, err)
				require.Empty(t, b.Transfers)
			}
		})
	}
}
