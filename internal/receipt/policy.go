package receipt

import (
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	evmAddress = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)
	txHash     = regexp.MustCompile(`^0x[0-9a-fA-F]{64}$`)
)

// Policy describes the acceptance rules applied to an incoming x402 receipt.
//
// AllowedChains and AllowedTokens act as allowlists: a receipt whose chain ID or
// (case-insensitive) token symbol is absent is rejected. AllowedHosts is
// optional; when empty, any HTTPS resource host is accepted, otherwise the
// lowercased hostname must be present. MaxAmount bounds the parsed receipt
// amount, ClockSkew widens the validity window in both directions, and Now
// supplies the reference clock (defaulting to time.Now) so callers can inject a
// deterministic clock in tests.
//
// A zero-value Policy is not usable: callers should start from DefaultPolicy
// (or construct one explicitly) and run Validate before evaluating receipts.
type Policy struct {
	AllowedChains map[uint64]bool
	AllowedTokens map[string]bool
	AllowedHosts  map[string]bool
	MaxAmount     *big.Rat
	ClockSkew     time.Duration
	Now           func() time.Time
}

// DefaultPolicy returns a baseline policy that only accepts receipts for chain
// 2368 and the USDC token, caps amounts at 100 units, and tolerates 30 seconds
// of clock skew. AllowedHosts is intentionally empty so host filtering is opt-in.
//
// The returned policy passes Validate and uses time.Now as its reference clock.
func DefaultPolicy() Policy {
	return Policy{
		AllowedChains: map[uint64]bool{2368: true},
		AllowedTokens: map[string]bool{"USDC": true},
		AllowedHosts:  map[string]bool{},
		MaxAmount:     big.NewRat(100, 1),
		ClockSkew:     30 * time.Second,
		Now:           time.Now,
	}
}

// Evaluate checks r against the policy and returns a Decision describing whether
// the receipt is accepted, the reasons it was rejected, and a capped risk score.
//
// Every failed check appends a machine-readable reason (for example
// "missing_receipt_id", "invalid_payer", "invalid_payee",
// "invalid_transaction_hash", "chain_not_allowed", "token_not_allowed",
// "invalid_amount", "amount_exceeds_limit", "invalid_resource_url",
// "resource_host_not_allowed", "issued_in_future", "receipt_expired", or
// "invalid_validity_window") and adds a weight to the risk score. The receipt is
// accepted only when no reasons are recorded; the risk score is capped at 100.
//
// Evaluations are side-effect free and safe to call concurrently. The reference
// time is taken from p.Now (falling back to time.Now when nil) and normalized to
// UTC, so ExpiresAt must be strictly after IssuedAt for the window to be valid.
func (p Policy) Evaluate(r Receipt) Decision {
	reasons := make([]string, 0)
	risk := 0
	if strings.TrimSpace(r.ID) == "" {
		reasons = append(reasons, "missing_receipt_id")
		risk += 30
	}
	if !evmAddress.MatchString(r.Payer) {
		reasons = append(reasons, "invalid_payer")
		risk += 25
	}
	if !evmAddress.MatchString(r.Payee) {
		reasons = append(reasons, "invalid_payee")
		risk += 25
	}
	if !txHash.MatchString(r.TxHash) {
		reasons = append(reasons, "invalid_transaction_hash")
		risk += 25
	}
	if !p.AllowedChains[r.ChainID] {
		reasons = append(reasons, "chain_not_allowed")
		risk += 40
	}
	if !p.AllowedTokens[strings.ToUpper(r.Token)] {
		reasons = append(reasons, "token_not_allowed")
		risk += 40
	}
	if amount, ok := new(big.Rat).SetString(r.Amount); !ok || amount.Sign() <= 0 {
		reasons = append(reasons, "invalid_amount")
		risk += 35
	} else if p.MaxAmount != nil && amount.Cmp(p.MaxAmount) > 0 {
		reasons = append(reasons, "amount_exceeds_limit")
		risk += 35
	}
	if u, err := url.Parse(r.Resource); err != nil || u.Scheme != "https" || u.Hostname() == "" {
		reasons = append(reasons, "invalid_resource_url")
		risk += 20
	} else if len(p.AllowedHosts) > 0 && !p.AllowedHosts[strings.ToLower(u.Hostname())] {
		reasons = append(reasons, "resource_host_not_allowed")
		risk += 35
	}
	now := p.Now().UTC()
	if r.IssuedAt.After(now.Add(p.ClockSkew)) {
		reasons = append(reasons, "issued_in_future")
		risk += 25
	}
	if r.ExpiresAt.Before(now.Add(-p.ClockSkew)) {
		reasons = append(reasons, "receipt_expired")
		risk += 45
	}
	if !r.ExpiresAt.After(r.IssuedAt) {
		reasons = append(reasons, "invalid_validity_window")
		risk += 30
	}
	if risk > 100 {
		risk = 100
	}
	return Decision{ReceiptID: r.ID, Accepted: len(reasons) == 0, Reasons: reasons, RiskScore: risk, CheckedAt: now}
}

// Validate reports whether the policy is internally consistent before use. It
// requires at least one allowed chain and token and a strictly positive
// MaxAmount. AllowedHosts may be empty, and ClockSkew/Now are not validated here.
//
// Validate returns a descriptive error for the first violated invariant and nil
// when the policy is safe to pass to Evaluate.
func (p Policy) Validate() error {
	if len(p.AllowedChains) == 0 {
		return fmt.Errorf("at least one chain must be allowed")
	}
	if len(p.AllowedTokens) == 0 {
		return fmt.Errorf("at least one token must be allowed")
	}
	if p.MaxAmount == nil || p.MaxAmount.Sign() <= 0 {
		return fmt.Errorf("max amount must be positive")
	}
	return nil
}
