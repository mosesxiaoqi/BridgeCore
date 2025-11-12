package bridge

import (
	"context"
	_ "eva-bridge-evm-go/internal/config"
	_ "eva-bridge-evm-go/internal/dao"
	"eva-bridge-evm-go/internal/log"
	_ "eva-bridge-evm-go/internal/model"
	"eva-bridge-evm-go/internal/service"
	_ "eva-bridge-evm-go/internal/service"
	_ "fmt"
	"time"
	_ "time"

	_ "github.com/gogf/gf/v2/os/gtimer"
)

func UpdateOrderStatus(ctx context.Context) error {
	interval := 8 * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			log.Logger.Infof("UpdateOrderStatus 调用")
			if err := service.Bridge.UpdateOrderStatus(ctx); err != nil {
				log.Logger.Errorf("UpdateOrderStatus err: %v", err)
				return err
			}
		}
	}
}
