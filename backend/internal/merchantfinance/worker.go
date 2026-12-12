package merchantfinance

import (
	"context"
	"log"
	"time"

	"grepmind-near/backend/pkg/database"
)

// CycleObserver, when set by the API binary, receives one call per accounting
// worker cycle (Phase 9B.2 observability). Nil by default (tests unaffected).
var CycleObserver func(success bool)

// RunAccountingWorker processes one locked event per database transaction. A
// cancelled call rolls back its claim and any postings together.
func RunAccountingWorker(ctx context.Context, db *database.DB, environment string) {
	if environment != "qa" && environment != "test" {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, err := ProcessAccountingEvent(ctx, db)
			if CycleObserver != nil {
				CycleObserver(err == nil)
			}
			if err != nil && ctx.Err() == nil {
				log.Printf("QA merchant accounting worker: %v", err)
			}
		}
	}
}

func ProcessAccountingEvent(ctx context.Context, db interface {
	GetContext(context.Context, any, string, ...any) error
}) (string, error) {
	var allocationAvailable bool
	if err := db.GetContext(ctx, &allocationAvailable, "SELECT to_regprocedure('public.process_qa_receipt_allocation()') IS NOT NULL"); err != nil {
		return "", err
	}
	if allocationAvailable {
		var outcome string
		if err := db.GetContext(ctx, &outcome, "SELECT public.process_qa_receipt_allocation()"); err != nil || outcome != "idle" {
			return outcome, err
		}
	}
	var available bool
	if err := db.GetContext(ctx, &available, `SELECT to_regprocedure('public.process_qa_merchant_accounting()') IS NOT NULL`); err != nil || !available {
		return "disabled", err
	}
	var outcome string
	err := db.GetContext(ctx, &outcome, `SELECT public.process_qa_merchant_accounting()`)
	return outcome, err
}
