// dispatcher.go
package indexer

import (
	"context"
	"encoding/json"
	"eva-bridge-evm-go/internal/config"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	db "eva-bridge-evm-go/internal/indexer/db"
	events "eva-bridge-evm-go/internal/indexer/events"

	"github.com/jackc/pgx/v5"
	"github.com/segmentio/kafka-go"
)

func RunDispatcher(ctx context.Context, db *db.DB) error {
	brokers := config.Manager.Config.Secret.EvaContractConfig.KafkaBrokers
	if brokers == "" {
		return fmt.Errorf("[dispatcher] missing KAFKA_BROKERS")
	}
	batchSz, _ := strconv.Atoi(os.Getenv("DISPATCH_BATCH"))
	if batchSz <= 0 {
		batchSz = 200
	}

	// 用一个 writer，动态改 Topic 时每条 message 里设置 Topic
	w := &kafka.Writer{
		Addr:         kafka.TCP(strings.Split(brokers, ",")...),
		Topic:        "events.bridge",
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		// 不设置 Topic（我们按每条记录指定）
	}
	defer w.Close()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		// 一批取出 outbox 未发送的记录
		rows, err := fetchAndMarkOutbox(ctx, db, batchSz)
		if err != nil {
			log.Printf("[dispatcher] fetch batch err: %v", err)
			time.Sleep(time.Second)
			continue
		}
		if len(rows) == 0 {
			log.Printf("[dispatcher] rows empty")
			continue
		}

		// 发送到 Kafka
		msgs := make([]kafka.Message, 0, len(rows))
		for _, r := range rows {

			valueBytes, err := json.Marshal(r)
			if err != nil {
				log.Printf("[dispatcher] marshal outbox row err: %v", err)
				continue
			}
			msgs = append(msgs, kafka.Message{
				Key:   []byte(r.Key),
				Value: valueBytes,
			})
			log.Printf("[dispatcher] new kafka msg key=%s value=%s, to_account=%s", r.Key, string(valueBytes), r.To_account)
		}
		if err := w.WriteMessages(ctx, msgs...); err != nil {
			log.Printf("[dispatcher] write messages err: %v", err)
			// 不标记 sent_at，下次再重试
			continue
		}

		// 标记已发送
		if err := markOutboxSent(ctx, db, rows); err != nil {
			log.Printf("[dispatcher] mark sent err: %v", err)
		}
	}
}

// 直接把 outbox 的未发送记录打 sent_at=now() 并 RETURNING
func fetchAndMarkOutbox(ctx context.Context, db *db.DB, limit int) ([]events.OutboxRow, error) {
	tx, err := db.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	q := `
    WITH cte AS (
      SELECT id
      FROM eva_bridge.outbox
      WHERE sent_at IS NULL
        AND needs_confirm = FALSE        -- ✅ 只取已解锁
      ORDER BY id
      LIMIT $1
      FOR UPDATE SKIP LOCKED
    )
    UPDATE eva_bridge.outbox o
    SET sent_at = NOW()
    FROM cte
    WHERE o.id = cte.id
    RETURNING
      o.order_id, o.topic, o.key,
      o.from_account, o.to_account, o.source_chain_id, o.chain_id,
      o.quantity, o.quantity_symbol, o.quantity_precision;

    `

	rows, err := tx.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []events.OutboxRow
	for rows.Next() {
		var r events.OutboxRow
		if err := rows.Scan(&r.Order_id, &r.Topic, &r.Key, &r.From_account, &r.To_account, &r.Source_chain_id, &r.ChainID, &r.Quantity, &r.Quantity_symbol, &r.Quantity_precision); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 这里就可以提交；这些记录已经“被标记已发送”，其他消费者拿不到
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

func markOutboxSent(ctx context.Context, db *db.DB, rows []events.OutboxRow) error {
	tx, err := db.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, r := range rows {
		batch.Queue(`UPDATE eva_bridge.outbox SET sent_at=NOW() WHERE order_id=$1 AND sent_at IS NULL`, r.Order_id)
	}
	br := tx.SendBatch(ctx, batch)
	if err := br.Close(); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
