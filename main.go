package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/global"
	indexer "eva-bridge-evm-go/internal/indexer"
	configuration "eva-bridge-evm-go/internal/indexer/config"
	db "eva-bridge-evm-go/internal/indexer/db"
	events "eva-bridge-evm-go/internal/indexer/events"
	"eva-bridge-evm-go/internal/log"
	"eva-bridge-evm-go/router"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gin-gonic/gin"
)

func main() {
	defer func() {
		if err := recover(); err != nil {
			log.Logger.Fatalf("PANIC: %v\n%s", err, debug.Stack())
		}
	}()
	// 1) 全局初始化（配置/日志/模型等）
	global.Init()

	// 2) 进程级 ctx（支持 Ctrl+C 优雅退出）
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 3) DB
	dbDSN := config.Manager.Config.Secret.EvaContractConfig.Db_dsn
	db, err := db.OpenDB(ctx, dbDSN) // ← 确保是导出的函数
	if err != nil {
		log.Logger.Fatalf("open db: %v", err)
	}
	defer db.Close()

	// 4) EVA RPC
	eva_rpcURL := config.Manager.Config.Public.EvaRpc
	eva_cli, err := ethclient.DialContext(ctx, eva_rpcURL)
	if err != nil {
		log.Logger.Fatalf("dial rpc: %v", err)
	}
	defer eva_cli.Close()
	chainID, err := eva_cli.ChainID(ctx)
	if err != nil {
		log.Logger.Fatalf("chain id: %v", err)
	}

	bsc_rpcURL := config.Manager.Config.Public.BscRpc
	bsc_cli, err := ethclient.DialContext(ctx, bsc_rpcURL)
	if err != nil {
		log.Logger.Fatalf("dial bsc rpc: %v", err)
	}
	defer bsc_cli.Close()

	bscChainID, err := bsc_cli.ChainID(ctx)
	if err != nil {
		log.Logger.Fatalf("bsc chain id: %v", err)
	}

	events.Init(eva_cli, bsc_cli)

	// BSC 扫描器
	bscScanCfg := indexer.ScanLoadConfig(ctx, bsc_rpcURL, config.Manager.Config.Secret.BscContractConfig.StartBlock)
	bsc_sc := indexer.NewScanner(bscScanCfg, db, bsc_cli)

	cfg := configuration.BridgeLoadConfig(config.Manager.Config.Secret.EvaContractConfig.KafkaBrokers)
	pRouter := indexer.BuildRouter(db)

	proc, err := indexer.NewProcessor(cfg, pRouter)
	if err != nil {
		log.Logger.Fatalf("new processor: %v", err)
	}
	defer proc.Close()

	scancfg := indexer.ScanLoadConfig(ctx, config.Manager.Config.Public.EvaRpc, config.Manager.Config.Secret.EvaContractConfig.StartBlock)
	eva_sc := indexer.NewScanner(scancfg, db, eva_cli)

	gin.SetMode(gin.ReleaseMode)
	httpApp := gin.New()
	router.Init(httpApp) // 你的 router.Init：中间件+路由注册
	addr := fmt.Sprintf("%s:%d", config.Manager.Config.Public.App.Host, config.Manager.Config.Public.App.Port)
	srv := &http.Server{Addr: addr, Handler: httpApp}

	grp, gctx := errgroup.WithContext(ctx)

	// 扫链
	grp.Go(func() error {
		log.Logger.Infof("[scanner] start")
		return eva_sc.Run(gctx, "0x5e70ac1A6AFf2D6DD3779F67934795B02125Cf1B")
	})

	// 确认器
	grp.Go(func() error {
		log.Logger.Infof("[confirmer] start")
		return indexer.RunConfirmer(gctx, db, eva_cli, chainID.Int64()) // ← 确保导出
	})

	// 扫链（BSC）
	grp.Go(func() error {
		log.Logger.Infof("[scanner:bsc] start (chainID=%s)", bscChainID.String())
		return bsc_sc.Run(gctx, "0xD5D9d6aF6316Bf20D622413E3A814A1C0c0f19b1")
	})

	// 确认器（BSC）
	grp.Go(func() error {
		log.Logger.Infof("[confirmer:bsc] start (chainID=%s)", bscChainID.String())
		return indexer.RunConfirmer(gctx, db, bsc_cli, bscChainID.Int64())
	})

	// 分发器
	grp.Go(func() error {
		log.Logger.Infof("[dispatcher] start")
		return indexer.RunDispatcher(gctx, db) // ← 确保导出
	})

	// 业务处理（Kafka 消费）
	grp.Go(func() error {
		log.Logger.Infof("[processor] start")
		return proc.Run(gctx)
	})

	// // 合约相关定时任务
	// grp.Go(func() error {
	// 	log.Logger.Infof("[task] start UpdateOrderStatus loop")
	// 	return task.Handle(gctx) // 用 gctx，可随进程优雅退出
	// })

	// HTTP
	grp.Go(func() error {
		log.Logger.Infof("[http] listening on %s", addr)
		// 在单独 goroutine 里跑服务器，把错误送到 chan
		errCh := make(chan error, 1)
		go func() {
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errCh <- err
				return
			}
			errCh <- nil
		}()
		select {
		case <-gctx.Done():
			// 收到 Ctrl+C / SIGTERM，优雅关机
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutdownCtx)
			return gctx.Err() // 让 errgroup 知道是被取消
		case err := <-errCh:
			return err // 如果服务器自行报错/退出
		}
	})

	// 9) 等待任一组件退出
	if err := grp.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		log.Logger.Errorf("stopped with error: %v", err)
	}

	log.Logger.Info("all components stopped")
}
