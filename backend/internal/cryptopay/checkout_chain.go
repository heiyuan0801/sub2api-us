package cryptopay

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
	"golang.org/x/crypto/sha3"
)

// Supported watch-only mainnet chain identifiers.
const (
	CheckoutTRON  = "tron"
	ChainPolygon  = "polygon"
	ChainEthereum = "ethereum"
	ChainBSC      = "bsc"
	ChainArbitrum = "arbitrum"
	ChainXLayer   = "xlayer"
	ChainPlasma   = "plasma"
)

const (
	erc20TransferTopic = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
	maxRPCResponseSize = 4 << 20
)

type evmUSDTNetworkSpec struct {
	chain         string
	chainID       uint64
	contract      string
	decimals      int
	confirmations int
}

// Fixed mainnet USDT contracts, EIP-155 chain IDs, decimals, and minimum
// confirmation depths. Never derived from untrusted RPC metadata.
var evmUSDTNetworks = []evmUSDTNetworkSpec{
	{ChainPolygon, 137, "0xc2132d05d31c914a87c6611c10748aeb04b58e8f", 6, 5},
	{ChainEthereum, 1, "0xdac17f958d2ee523a2206206994597c13d831ec7", 6, 64},
	{ChainBSC, 56, "0x55d398326f99059ff775485246999027b3197955", 18, 3},
	{ChainArbitrum, 42161, "0xfd086bc7cd5c481dcc9c85ebe478a1c0b69fcbb9", 6, 5},
	{ChainXLayer, 196, "0x779ded0c9e1022225f8e0630b35a9b54be713736", 6, 5},
	{ChainPlasma, 9745, "0xb8ce59fc3717ada4c02eadf9682a9e934f625ebb", 6, 5},
}

func evmChainID(chain string) uint64 {
	for _, spec := range evmUSDTNetworks {
		if spec.chain == chain {
			return spec.chainID
		}
	}
	return 0
}

func acceptUSDT(chain, contract string, decimals int) bool {
	for _, spec := range evmUSDTNetworks {
		if spec.chain == chain && spec.decimals == decimals && strings.EqualFold(spec.contract, contract) {
			return true
		}
	}
	return false
}

func newCheckoutHTTPClient(timeout time.Duration) *http.Client {
	client := urlvalidator.NewSafeHTTPClient(urlvalidator.OutboundPolicy{
		AllowPrivate:      false,
		AllowInsecureHTTP: false,
	}, urlvalidator.HTTPClientOptions{
		Timeout:               timeout,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   8,
	})
	// Never follow redirects on RPC/indexer calls so credentials in URLs or
	// headers cannot be redirected to another host.
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return client
}

// --- Pure-Go Base58Check (for TRON mainnet addresses) ---

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

var base58Index = func() [128]int8 {
	var table [128]int8
	for i := range table {
		table[i] = -1
	}
	for i := 0; i < len(base58Alphabet); i++ {
		table[base58Alphabet[i]] = int8(i)
	}
	return table
}()

func base58Decode(input string) ([]byte, error) {
	if input == "" {
		return nil, errors.New("empty base58")
	}
	value := new(big.Int)
	base := big.NewInt(58)
	for i := 0; i < len(input); i++ {
		ch := input[i]
		if ch >= 128 || base58Index[ch] < 0 {
			return nil, errors.New("invalid base58 character")
		}
		value.Mul(value, base)
		value.Add(value, big.NewInt(int64(base58Index[ch])))
	}
	decoded := value.Bytes()
	zeros := 0
	for zeros < len(input) && input[zeros] == '1' {
		zeros++
	}
	out := make([]byte, zeros+len(decoded))
	copy(out[zeros:], decoded)
	return out, nil
}

func base58CheckDecode(input string) (payload []byte, version byte, err error) {
	raw, err := base58Decode(input)
	if err != nil || len(raw) < 5 {
		return nil, 0, errors.New("invalid base58check")
	}
	body := raw[:len(raw)-4]
	checksum := raw[len(raw)-4:]
	first := sha256.Sum256(body)
	second := sha256.Sum256(first[:])
	if !bytes.Equal(checksum, second[:4]) {
		return nil, 0, errors.New("invalid base58check checksum")
	}
	return body[1:], body[0], nil
}

func base58CheckEncode(payload []byte, version byte) string {
	body := make([]byte, 1+len(payload))
	body[0] = version
	copy(body[1:], payload)
	first := sha256.Sum256(body)
	second := sha256.Sum256(first[:])
	full := append(body, second[:4]...)

	zeros := 0
	for zeros < len(full) && full[zeros] == 0 {
		zeros++
	}
	n := new(big.Int).SetBytes(full)
	base := big.NewInt(58)
	mod := new(big.Int)
	var chars []byte
	for n.Sign() > 0 {
		n.QuoRem(n, base, mod)
		chars = append(chars, base58Alphabet[mod.Int64()])
	}
	for i := 0; i < zeros; i++ {
		chars = append(chars, '1')
	}
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars)
}

// --- Pure-Go EVM EIP-55 address validation ---

func validHexBytes(value string, size int) bool {
	if !strings.HasPrefix(value, "0x") || len(value) != 2+size*2 {
		return false
	}
	_, err := hex.DecodeString(value[2:])
	return err == nil
}

func validEVMAddress(addr string) bool {
	return validHexBytes(addr, 20)
}

func isZeroAddress(addr string) bool {
	trimmed := strings.TrimPrefix(strings.ToLower(addr), "0x")
	return trimmed == "" || strings.Trim(trimmed, "0") == ""
}

func isZeroHash(hash string) bool {
	trimmed := strings.TrimPrefix(strings.ToLower(hash), "0x")
	return trimmed == "" || strings.Trim(trimmed, "0") == ""
}

func validHash(hash string) bool {
	return validHexBytes(hash, 32) && !isZeroHash(hash)
}

// eip55Address returns the canonical EIP-55 checksummed 0x-prefixed address.
func eip55Address(addr string) (string, error) {
	if !validEVMAddress(addr) {
		return "", errors.New("invalid EVM address")
	}
	lowerHex := strings.ToLower(addr[2:])
	h := sha3.NewLegacyKeccak256()
	_, _ = h.Write([]byte(lowerHex))
	digest := h.Sum(nil)

	out := make([]byte, 42)
	out[0] = '0'
	out[1] = 'x'
	for i := 0; i < 40; i++ {
		c := lowerHex[i]
		if c >= 'a' && c <= 'f' {
			nibble := digest[i/2]
			if i%2 == 0 {
				nibble >>= 4
			} else {
				nibble &= 0x0f
			}
			if nibble >= 8 {
				c -= 'a' - 'A'
			}
		}
		out[i+2] = c
	}
	return string(out), nil
}

func parseHexUint64(value string) (uint64, error) {
	if !strings.HasPrefix(value, "0x") || len(value) <= 2 {
		return 0, errCheckoutNode
	}
	v, err := strconv.ParseUint(value[2:], 16, 64)
	if err != nil {
		return 0, errCheckoutNode
	}
	return v, nil
}

func encodeHexUint64(v uint64) string {
	return "0x" + strconv.FormatUint(v, 16)
}

func addressToTopic(addr string) string {
	return "0x" + strings.Repeat("0", 24) + strings.ToLower(strings.TrimPrefix(addr, "0x"))
}

func topicToAddress(topic string) string {
	return "0x" + strings.ToLower(topic[len(topic)-40:])
}

// --- Pure-Go EVM JSON-RPC 2.0 client & on-chain verification ---

var rpcSeq atomic.Int64

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// evmCall sends a single JSON-RPC 2.0 request to the configured HTTPS node.
// Never includes endpoint URLs or response payloads in errors.
func (n *CheckoutNode) evmCall(ctx context.Context, method string, params []any) (json.RawMessage, error) {
	if params == nil {
		params = []any{}
	}
	id := rpcSeq.Add(1)
	payload, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return nil, errCheckoutNode
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, errCheckoutNode
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return nil, errCheckoutNode
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxRPCResponseSize+1))
	if err != nil || resp.StatusCode != http.StatusOK || len(raw) > maxRPCResponseSize {
		return nil, errCheckoutNode
	}
	var decoded rpcResponse
	if err := json.Unmarshal(raw, &decoded); err != nil || decoded.Error != nil || len(bytes.TrimSpace(decoded.Result)) == 0 {
		return nil, errCheckoutNode
	}
	return decoded.Result, nil
}

func (n *CheckoutNode) evmVerifyChainID(ctx context.Context) error {
	expected := evmChainID(n.network.Chain)
	if expected == 0 {
		return errCheckoutNode
	}
	raw, err := n.evmCall(ctx, "eth_chainId", nil)
	if err != nil {
		return errCheckoutNode
	}
	var hexID string
	if json.Unmarshal(raw, &hexID) != nil {
		return errCheckoutNode
	}
	got, err := parseHexUint64(hexID)
	if err != nil || got != expected {
		return errCheckoutNode
	}
	return nil
}

type evmBlockHeader struct {
	Number    int64
	Timestamp time.Time
	Hash      string
}

func (n *CheckoutNode) evmBlockByTag(ctx context.Context, tag string) (evmBlockHeader, error) {
	raw, err := n.evmCall(ctx, "eth_getBlockByNumber", []any{tag, false})
	if err != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return evmBlockHeader{}, errCheckoutNode
	}
	var header struct {
		Number    string `json:"number"`
		Timestamp string `json:"timestamp"`
		Hash      string `json:"hash"`
	}
	if json.Unmarshal(raw, &header) != nil {
		return evmBlockHeader{}, errCheckoutNode
	}
	num, err := parseHexUint64(header.Number)
	if err != nil || num == 0 || num > 1<<53 {
		return evmBlockHeader{}, errCheckoutNode
	}
	ts, err := parseHexUint64(header.Timestamp)
	if err != nil || ts == 0 || ts > 1<<40 {
		return evmBlockHeader{}, errCheckoutNode
	}
	return evmBlockHeader{
		Number:    int64(num),
		Timestamp: time.Unix(int64(ts), 0),
		Hash:      header.Hash,
	}, nil
}

func (n *CheckoutNode) evmBlockNumber(ctx context.Context) (uint64, error) {
	raw, err := n.evmCall(ctx, "eth_blockNumber", nil)
	if err != nil {
		return 0, errCheckoutNode
	}
	var hexNum string
	if json.Unmarshal(raw, &hexNum) != nil {
		return 0, errCheckoutNode
	}
	return parseHexUint64(hexNum)
}

type evmRawLog struct {
	Address     string   `json:"address"`
	Topics      []string `json:"topics"`
	Data        string   `json:"data"`
	BlockNumber string   `json:"blockNumber"`
	BlockHash   string   `json:"blockHash"`
	TxHash      string   `json:"transactionHash"`
	LogIndex    string   `json:"logIndex"`
	Removed     bool     `json:"removed"`
}

type evmObservedTransfer struct {
	TxHash      string
	LogIndex    uint64
	From        string
	To          string
	Token       string
	Amount      *big.Int
	BlockNumber uint64
	BlockHash   string
}

func parseERC20TransferLog(log evmRawLog) (evmObservedTransfer, bool) {
	if log.Removed || len(log.Topics) != 3 || !strings.EqualFold(log.Topics[0], erc20TransferTopic) {
		return evmObservedTransfer{}, false
	}
	if !validHexBytes(log.Address, 20) || !validHexBytes(log.Topics[1], 32) || !validHexBytes(log.Topics[2], 32) || !validHexBytes(log.Data, 32) {
		return evmObservedTransfer{}, false
	}
	if !validHash(log.TxHash) || !validHash(log.BlockHash) {
		return evmObservedTransfer{}, false
	}
	blockNum, err := parseHexUint64(log.BlockNumber)
	if err != nil || blockNum == 0 {
		return evmObservedTransfer{}, false
	}
	logIndex, err := parseHexUint64(log.LogIndex)
	if err != nil {
		return evmObservedTransfer{}, false
	}
	amount, ok := new(big.Int).SetString(log.Data[2:], 16)
	if !ok || amount.Sign() <= 0 {
		return evmObservedTransfer{}, false
	}
	return evmObservedTransfer{
		TxHash:      strings.ToLower(log.TxHash),
		LogIndex:    logIndex,
		From:        topicToAddress(log.Topics[1]),
		To:          topicToAddress(log.Topics[2]),
		Token:       strings.ToLower(log.Address),
		Amount:      amount,
		BlockNumber: blockNum,
		BlockHash:   strings.ToLower(log.BlockHash),
	}, true
}

func (n *CheckoutNode) evmGetTransferLogs(ctx context.Context, from, to uint64) ([]evmObservedTransfer, error) {
	filter := map[string]any{
		"fromBlock": encodeHexUint64(from),
		"toBlock":   encodeHexUint64(to),
		"address":   []string{strings.ToLower(n.network.Contract)},
		"topics":    []any{erc20TransferTopic, nil, addressToTopic(n.address)},
	}
	raw, err := n.evmCall(ctx, "eth_getLogs", []any{filter})
	if err != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, errCheckoutNode
	}
	var rawLogs []evmRawLog
	if json.Unmarshal(raw, &rawLogs) != nil {
		return nil, errCheckoutNode
	}
	out := make([]evmObservedTransfer, 0, len(rawLogs))
	for _, entry := range rawLogs {
		if t, ok := parseERC20TransferLog(entry); ok {
			out = append(out, t)
		}
	}
	return out, nil
}

// evmIsFinal verifies chain-specific finality before binding a transfer:
//   - BSC requires BOTH the "finalized" block tag (>= blockNumber) AND depth.
//   - Other EVM chains enforce the "safe" block tag when supported, PLUS depth.
func (n *CheckoutNode) evmIsFinal(ctx context.Context, blockNumber, confirmations uint64) (bool, error) {
	if n.network.Chain == ChainBSC {
		finalized, err := n.evmBlockByTag(ctx, "finalized")
		if err != nil {
			return false, errCheckoutNode
		}
		if uint64(finalized.Number) < blockNumber {
			return false, nil
		}
	} else {
		if safe, err := n.evmBlockByTag(ctx, "safe"); err == nil {
			if blockNumber > uint64(safe.Number) {
				return false, nil
			}
		}
	}
	head, err := n.evmBlockNumber(ctx)
	if err != nil {
		return false, errCheckoutNode
	}
	return head >= blockNumber && head-blockNumber >= confirmations, nil
}

type evmReceipt struct {
	BlockNumber uint64
	BlockHash   string
	TxHash      string
	Logs        []evmRawLog
}

func (n *CheckoutNode) evmVerifyReceipt(ctx context.Context, txHash string) (*evmReceipt, error) {
	raw, err := n.evmCall(ctx, "eth_getTransactionReceipt", []any{txHash})
	if err != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, errCheckoutNode
	}
	var decoded struct {
		Status      string      `json:"status"`
		BlockNumber string      `json:"blockNumber"`
		BlockHash   string      `json:"blockHash"`
		TxHash      string      `json:"transactionHash"`
		Logs        []evmRawLog `json:"logs"`
	}
	if json.Unmarshal(raw, &decoded) != nil {
		return nil, errCheckoutNode
	}
	status, err := parseHexUint64(decoded.Status)
	if err != nil || status != 1 {
		return nil, errCheckoutNode
	}
	blockNum, err := parseHexUint64(decoded.BlockNumber)
	if err != nil || blockNum == 0 || !validHash(decoded.BlockHash) || !validHash(decoded.TxHash) || !strings.EqualFold(decoded.TxHash, txHash) {
		return nil, errCheckoutNode
	}
	return &evmReceipt{
		BlockNumber: blockNum,
		BlockHash:   strings.ToLower(decoded.BlockHash),
		TxHash:      strings.ToLower(decoded.TxHash),
		Logs:        decoded.Logs,
	}, nil
}

func (n *CheckoutNode) evmVerifyCanonicalBlockTimestamp(ctx context.Context, receipt *evmReceipt) (time.Time, error) {
	if receipt == nil {
		return time.Time{}, errCheckoutNode
	}
	header, err := n.evmBlockByTag(ctx, encodeHexUint64(receipt.BlockNumber))
	if err != nil || uint64(header.Number) != receipt.BlockNumber || !validHash(header.Hash) || !strings.EqualFold(header.Hash, receipt.BlockHash) {
		return time.Time{}, errCheckoutNode
	}
	return header.Timestamp, nil
}

func extractReceiptTransfers(receipt *evmReceipt) []evmObservedTransfer {
	if receipt == nil {
		return nil
	}
	out := make([]evmObservedTransfer, 0, len(receipt.Logs))
	for _, entry := range receipt.Logs {
		t, ok := parseERC20TransferLog(entry)
		if !ok {
			continue
		}
		if t.BlockNumber != receipt.BlockNumber || !strings.EqualFold(t.BlockHash, receipt.BlockHash) || !strings.EqualFold(t.TxHash, receipt.TxHash) {
			continue
		}
		out = append(out, t)
	}
	return out
}
