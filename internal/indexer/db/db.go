package db

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// eventRow 是我们落库的最小字段集合（payload 暂存原始 topics/data，方便后续解析）
type EventRow struct {
	Order_id           *big.Int        `db:"order_id"`
	Target_chain_id    int64           `db:"target_chain_id"`
	Source_chain_id    int64           `db:"source_chain_id"`
	Side               string          `db:"side"`
	From_account       common.Address  `db:"from_account"`
	To_account         string          `db:"to_account"`
	Quantity           decimal.Decimal `db:"quantity"`
	Quantity_symbol    string          `db:"quantity_symbol"`
	Quantity_precision int64           `db:"quantity_precision"`
	Token              common.Address  `db:"token"`
	Status             int64           `db:"status"`
	Block_num          uint64          `db:"block_num"`
	Created_time       time.Time       `db:"created_time"`
	Topic0             common.Hash     `db:"topic0"`
	TxHash             common.Hash     `db:"txHash"`
	LogIndex           uint            `db:"logIndex"`
	Confirmed          bool            `db:"confirmed"`
}

type OutboxRow struct {
	Topic             common.Hash     `db:"topic"`
	Key               string          `db:"key"`
	From_account      common.Address  `db:"from_account"`
	ToAccount         common.Address  `db:"to_account"`
	Source_chain_id   int64           `db:"source_chain_id"`
	ChainID           int64           `db:"chain_id"`
	Quantity          decimal.Decimal `db:"quantity"`
	QuantitySymbol    string          `db:"quantity_symbol"`
	QuantityPrecision int             `db:"quantity_precision"`
	NeedsConfirm      bool            `db:"needs_confirm"`
	BlockNum          uint64          `db:"block_num"`
	Order_id          *big.Int        `db:"order_id"`
	CreatedAt         time.Time       `db:"created_at"`
}

type DB struct {
	Pool *pgxpool.Pool
}

func OpenDB(ctx context.Context, dsn string) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Printf("parse dsn: %v", err)
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Printf("open db: %v", err)
		return nil, err
	}

	// 1) Ping
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		log.Printf("db ping failed: %v", err)
		return nil, err
	}

	// 2) 自检：当前库/用户/schema/search_path
	var dbname, user, schema, searchPath string
	if err := pool.QueryRow(ctx, `select current_database(), current_user, current_schema()`).Scan(&dbname, &user, &schema); err != nil {
		pool.Close()
		log.Printf("introspection failed: %v", err)
		return nil, err
	}
	_ = pool.QueryRow(ctx, `show search_path`).Scan(&searchPath)
	log.Printf("[db] connected db=%s user=%s schema=%s search_path=%s", dbname, user, schema, searchPath)

	db := &DB{Pool: pool}
	// if err := db.initSchema(ctx); err != nil {
	// 	pool.Close()
	// 	log.Printf("init schema: %v", err)
	// 	return nil, err
	// }
	return db, nil
}

func (d *DB) Close() { d.Pool.Close() }

func (d *DB) tableExists(ctx context.Context, schema, table string) (bool, error) {
	// schema.table 形式更稳
	qname := fmt.Sprintf("%s.%s", schema, table)
	var ok bool
	err := d.Pool.QueryRow(ctx, `select to_regclass($1) is not null`, qname).Scan(&ok)
	return ok, err
}

func (d *DB) initSchema(ctx context.Context) error {

	// 1) 确认 events 已存在；不存在就报错（避免误建错结构）
	exists, err := d.tableExists(ctx, "eva_bridge", "amc_order")
	if err != nil {
		return err
	}
	if !exists {
		log.Printf("[scanner] required table 'amc_order' does not exist; run DB migration first")
		return err
	}
	sql := `
CREATE TABLE IF NOT EXISTS eva_bridge.heights (
  chain_id BIGINT PRIMARY KEY,
  last_scanned BIGINT NOT NULL DEFAULT 0,
  updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS eva_bridge.outbox (
  id BIGSERIAL PRIMARY KEY,
  topic TEXT NOT NULL,
  key TEXT NOT NULL,
  from_account TEXT NOT NULL DEFAULT '',
  to_account TEXT NOT NULL,
  source_chain_id NUMERIC NOT NULL DEFAULT 0,
  chain_id NUMERIC NOT NULL,
  quantity NUMERIC NOT NULL,
  quantity_symbol TEXT NOT NULL,
  quantity_precision INT NOT NULL,
  needs_confirm BOOLEAN NOT NULL DEFAULT FALSE,
  block_num NUMERIC NOT NULL,
  order_id NUMERIC,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  sent_at TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_outbox_topic_key
    ON eva_bridge.outbox (topic, key);

ALTER TABLE eva_bridge.amc_order
  ADD COLUMN IF NOT EXISTS topic0 TEXT,
  ADD COLUMN IF NOT EXISTS tx_hash BYTEA,
  ADD COLUMN IF NOT EXISTS log_index INT,
  ADD COLUMN IF NOT EXISTS source_chain_id NUMERIC,
  ADD COLUMN IF NOT EXISTS confirmed BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX IF NOT EXISTS ux_amc_order_txhash_logindex
	ON eva_bridge.amc_order (tx_hash, log_index);

CREATE INDEX IF NOT EXISTS idx_outbox_unsent ON eva_bridge.outbox(sent_at) WHERE sent_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_outbox_ready
  ON eva_bridge.outbox(needs_confirm, sent_at, chain_id, block_num);
CREATE INDEX IF NOT EXISTS idx_events_block ON eva_bridge.amc_order(block_num);
CREATE INDEX IF NOT EXISTS idx_events_status ON eva_bridge.amc_order(status);
`
	tx, err := d.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	_, err = tx.Exec(ctx, sql)
	return err
}

func (d *DB) GetLastScanned(ctx context.Context, chainID int64) (uint64, error) {
	var v sqlNullInt64
	err := d.Pool.QueryRow(ctx, `SELECT last_scanned FROM eva_bridge.heights WHERE chain_id=$1`, chainID).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err2 := d.Pool.Exec(ctx, `INSERT INTO eva_bridge.heights(chain_id,last_scanned) VALUES($1,0) ON CONFLICT (chain_id) DO NOTHING`, chainID)
		if err2 != nil {
			return 0, err2
		}
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if !v.Valid {
		return 0, nil
	}
	if v.Int64 < 0 {
		return 0, nil
	}
	return uint64(v.Int64), nil
}

func (d *DB) UpdateLastScanned(ctx context.Context, chainID int64, to uint64) error {
	if to > math.MaxInt64 {
		return fmt.Errorf("height overflow: %d", to)
	}
	log.Printf("[scanner] save last_scanned chain=%d -> %d", chainID, to)

	_, err := d.Pool.Exec(ctx, `
INSERT INTO eva_bridge.heights(chain_id,last_scanned,updated_at) VALUES($1,$2,NOW())
ON CONFLICT (chain_id) DO UPDATE SET last_scanned=EXCLUDED.last_scanned, updated_at=NOW()
`, chainID, int64(to))
	return err
}

func (db *DB) UpdateOrderStatus(ctx context.Context, orderID string, status int) (*EventRow, error) {
	var o EventRow
	var orderIDText string
	err := db.Pool.QueryRow(ctx, `
        UPDATE eva_bridge.amc_order
        SET status = $1
        WHERE order_id = $2
        RETURNING order_id, to_account, quantity, target_chain_id, source_chain_id;
    `, status, orderID).Scan(
		&orderIDText,
		&o.To_account,
		&o.Quantity,
		&o.Target_chain_id,
		&o.Source_chain_id,
	)
	if err != nil {
		return nil, err
	}
	o.Order_id = new(big.Int)
	o.Order_id.SetString(orderIDText, 10)
	return &o, nil
}

func (d *DB) UnlockOutboxUpTo(ctx context.Context, chainID int64, safeHeight uint64) (int64, error) {
	cmd, err := d.Pool.Exec(ctx, `
        UPDATE eva_bridge.outbox
        SET needs_confirm = FALSE
        WHERE needs_confirm = TRUE
          AND chain_id = $1
          AND block_num <= $2
    `, chainID, int64(safeHeight))
	if err != nil {
		return 0, err
	}
	return cmd.RowsAffected(), nil
}

type sqlNullInt64 struct {
	Int64 int64
	Valid bool
}

func (n *sqlNullInt64) Scan(v any) error {
	switch t := v.(type) {
	case int64:
		n.Int64, n.Valid = t, true
	default:
		log.Printf("[scanner] unexpected %T", v)
		return nil
	}
	return nil
}

// 将 event + outbox 写入同一事务，保证幂等与一致性
func (d *DB) InsertEventAndOutbox(ctx context.Context, ev EventRow) error {
	tx, err := d.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
INSERT INTO eva_bridge.amc_order (order_id, target_chain_id, source_chain_id, side, from_account, to_account, quantity, quantity_symbol, quantity_precision, token, status, block_num, created_time, present, topic0, tx_hash, log_index, confirmed)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
ON CONFLICT (tx_hash, log_index) DO NOTHING
`,
		ev.Order_id.String(),
		ev.Target_chain_id,
		ev.Source_chain_id,
		ev.Side,
		ev.From_account.Hex(),
		ev.To_account,
		ev.Quantity.String(),
		ev.Quantity_symbol,
		ev.Quantity_precision,
		ev.Token.Hex(),
		ev.Status,
		ev.Block_num,
		ev.Created_time.Unix(),
		1,
		ev.Topic0.Hex(),
		ev.TxHash.Bytes(),
		int(ev.LogIndex),
		ev.Confirmed,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (d *DB) InsertOutboxWithConfirm(
	ctx context.Context,
	out OutboxRow,
) error {
	_, err := d.Pool.Exec(ctx, `
        INSERT INTO eva_bridge.outbox(topic, key, to_account, source_chain_id, chain_id, quantity, quantity_symbol, quantity_precision, needs_confirm, block_num, order_id)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
        ON CONFLICT (topic, key) DO NOTHING
    `,
		out.Topic.Hex(),
		out.Key,
		out.ToAccount.Hex(),
		out.Source_chain_id,
		out.ChainID,
		out.Quantity,
		out.QuantitySymbol,
		out.QuantityPrecision,
		out.NeedsConfirm,
		out.BlockNum,
		out.Order_id.String())
	return err
}
