package ledger

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/probableacade/kite-x402-receipt-auditor/internal/receipt"
)

func TestLedgerPersistsAndBlocksReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	r := receipt.Receipt{ID: "pay_01", TxHash: "0xabc"}
	d := receipt.Decision{ReceiptID: r.ID, Accepted: true, CheckedAt: time.Now()}
	if err := l.Append(r, d); err != nil {
		t.Fatal(err)
	}
	if err := l.Append(r, d); !errors.Is(err, ErrReplay) {
		t.Fatalf("expected replay error, got %v", err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.List(10); len(got) != 1 || got[0].Receipt.ID != r.ID {
		t.Fatalf("unexpected entries: %#v", got)
	}
	if stats := reopened.Stats(); stats.Total != 1 || stats.Accepted != 1 || stats.Rejected != 0 {
		t.Fatalf("unexpected stats: %#v", stats)
	}
}

func TestLedgerRejectsBlankReceiptID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	r := receipt.Receipt{ID: "", TxHash: "0xdef"}
	d := receipt.Decision{ReceiptID: r.ID, Accepted: true, CheckedAt: time.Now()}
	if err := l.Append(r, d); err == nil {
		t.Fatal("expected error for blank receipt ID, got nil")
	}
	if got := l.List(10); len(got) != 0 {
		t.Fatalf("expected no entries after rejected append, got %#v", got)
	}
}

func TestLedgerCountsRejectedDecisions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	r := receipt.Receipt{ID: "pay_02", TxHash: "0x123"}
	d := receipt.Decision{ReceiptID: r.ID, Accepted: false, CheckedAt: time.Now()}
	if err := l.Append(r, d); err != nil {
		t.Fatal(err)
	}
	if got := l.List(10); len(got) != 1 || got[0].Decision.Accepted {
		t.Fatalf("unexpected entries: %#v", got)
	}
	if stats := l.Stats(); stats.Total != 1 || stats.Accepted != 0 || stats.Rejected != 1 {
		t.Fatalf("unexpected stats: %#v", stats)
	}
}
