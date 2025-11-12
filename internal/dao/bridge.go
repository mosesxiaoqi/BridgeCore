package dao

import (
	v1 "eva-bridge-evm-go/api/v1"
	"eva-bridge-evm-go/internal/core/pgsql"
	"fmt"
)

var BridgeDao = &dBridge{}

type dBridge struct{}

func (d *dBridge) QueryOrder(account string, limit, offset int) ([]v1.Order, int64, error) {
	query := `SELECT  side, from_account,to_account,quantity,quantity_symbol,status,created_time,target_chain_id,source_chain_id,quantity_precision FROM eva_bridge.amc_order
				WHERE from_account ='%s' or to_account='%s' order by created_time desc `

	var tokenList []v1.Order

	query = fmt.Sprintf(query, account, account)

	var count int64

	subQuery := fmt.Sprintf(`SELECT count(*) as count FROM (%s) as nc`, query)
	_, err := pgsql.PgAmax.Query(&count, subQuery)
	if err != nil {
		return tokenList, 0, err
	}

	query = fmt.Sprintf(`%s LIMIT %d OFFSET %d`, query, limit, offset)

	_, err = pgsql.PgAmax.Query(&tokenList, query)
	if err != nil {
		return tokenList, count, err
	}

	return tokenList, count, nil
}

func (d *dBridge) QueryTokenConf(limit, offset int) ([]v1.TokenConf, int64, error) {
	query := `SELECT  in_sym, in_contract,in_contract,base_fee_symbol,base_fee_precision,fee_rate FROM eva_bridge.amc_token_conf order by block_num desc`

	var tokenList []v1.TokenConf

	query = fmt.Sprintf(query)

	var count int64

	subQuery := fmt.Sprintf(`SELECT count(*) as count FROM (%s) as nc`, query)
	_, err := pgsql.PgAmax.Query(&count, subQuery)
	if err != nil {
		return tokenList, 0, err
	}

	query = fmt.Sprintf(`%s LIMIT %d OFFSET %d`, query, limit, offset)

	_, err = pgsql.PgAmax.Query(&tokenList, query)
	if err != nil {
		return tokenList, count, err
	}

	return tokenList, count, nil
}

func (d *dBridge) QueryFillStatus() (int64, error) {
	query := `SELECT  irreversible FROM chain.fill_status`

	var irreversible int64

	query = fmt.Sprintf(query)

	_, err := pgsql.PgAmax.Query(&irreversible, query)
	if err != nil {
		return irreversible, err
	}

	return irreversible, nil
}
func (d *dBridge) QueryClaimWD(blockNum int64) ([]v1.ClaimWD, error) {
	query := `SELECT  order_id ,status,from_chain_id,expected_contract FROM eva_bridge.amc_claimwd where status=0 and block_num<= '%d' order by block_num limit 10`

	var irreversible []v1.ClaimWD

	query = fmt.Sprintf(query, blockNum)

	_, err := pgsql.PgAmax.Query(&irreversible, query)
	if err != nil {
		return irreversible, err
	}

	return irreversible, nil
}
func (d *dBridge) UpdateClaimWDStatus(orderId int64) error {
	query := `UPDATE "eva_bridge"."amc_claimwd" SET status = 1 WHERE  "order_id" = ?`

	_, err := pgsql.PgAmax.Exec(query, orderId)

	if err != nil {
		return err
	}

	return nil
}
