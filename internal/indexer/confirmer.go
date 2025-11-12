// confirmer.go
package indexer

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	db "eva-bridge-evm-go/internal/indexer/db"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/jackc/pgx/v5"
)

func getenvDefault(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func RunConfirmer(ctx context.Context, db *db.DB, rpc *ethclient.Client, chainID int64) error {
	pollMS, _ := strconv.Atoi(getenvDefault("CONFIRM_POLL_MS", "2000"))
	depth, _ := strconv.Atoi(getenvDefault("CONFIRMATIONS", "12"))

	ticker := time.NewTicker(time.Duration(pollMS) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		// 读链头
		head, err := rpc.HeaderByNumber(ctx, nil)
		if err != nil {
			log.Printf("[confirmer] head err: %v", err)
			continue
		}
		if head == nil {
			continue
		}
		log.Printf("[confirmer] head=%d", head.Number.Uint64())

		if head.Number.Uint64() < uint64(depth) {
			continue
		}
		safe := head.Number.Uint64() - uint64(depth)
		log.Printf("[confirmer] safehead=%d", safe)

		n, err := db.UnlockOutboxUpTo(ctx, chainID, safe)
		if err != nil {
			log.Printf("[confirmer] unlock outbox err: %v", err)
		}
		if n > 0 {
			log.Printf("[confirmer] unlocked %d outbox rows up to %d", n, safe)
		}

		if err := markConfirmedAndEnqueueOutbox(ctx, db, chainID, safe); err != nil {
			log.Printf("[confirmer] confirm+outbox err: %v", err)
			continue
		}
	}
}

func markConfirmedAndEnqueueOutbox(ctx context.Context, db *db.DB, chainID int64, safe uint64) error {
	tx, err := db.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	q := `
    WITH updated AS (
      UPDATE eva_bridge.amc_order
      SET confirmed = TRUE
      WHERE confirmed = FALSE
      	AND source_chain_id = $2
      	AND block_num <= $1
      RETURNING
        block_num,
        log_index,
        encode(tx_hash,'hex') AS tx_hex,
        source_chain_id,
        target_chain_id,
        from_account,
        to_account,
        quantity,
        quantity_symbol,
        quantity_precision,
        topic0,
        order_id
    )
    INSERT INTO eva_bridge.outbox (
      topic, key, from_account, to_account,
      source_chain_id, chain_id, quantity, quantity_symbol, quantity_precision, block_num, order_id
    )
    SELECT
      u.topic0,
      '0x' || u.tx_hex || ':' || u.log_index,
      u.from_account,
      u.to_account,
      u.source_chain_id,
      u.target_chain_id,
      u.quantity,
      u.quantity_symbol,
      u.quantity_precision,
      u.block_num,
      u.order_id
    FROM updated u
    ON CONFLICT (topic, key) DO NOTHING;
    `
	if _, err := tx.Exec(ctx, q, int64(safe), chainID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
