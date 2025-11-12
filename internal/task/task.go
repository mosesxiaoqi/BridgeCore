package task

import (
	"context"
	"eva-bridge-evm-go/internal/task/bridge"
)

func Handle(ctx context.Context) error {

	err := bridge.UpdateOrderStatus(ctx)

	return err

}

// func updateOrderStatus(ctx context.Context) error {

// 	err := bridge.UpdateOrderStatus(ctx)
// 	if err != nil {
// 		return err
// 	}
// 	return nil

// }
