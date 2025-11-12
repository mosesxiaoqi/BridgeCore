package configuration

import (
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// ======================= 配 置 =======================

type WorkerConfig struct {
	Brokers        []string
	GroupID        string
	Topics         []string // 例如: ["events.confirmed"]，也可包含 "events.orphaned","scan.raw"
	DLQTopic       string   // 可为空，表示不启用 DLQ
	Concurrency    int      // 并发 worker 数
	MaxRetry       int      // 每条消息最多重试次数（处理失败）
	RetryBackoffMs int      // 重试退避毫秒
}

func getenv(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func mustGetenv(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		log.Fatalf("missing env: %s", key)
	}
	return v
}

func getBrokers(brokers string) []string {
	s := brokers // 例如 "kafka-1:9092,kafka-2:9092"
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func BridgeLoadConfig(brokers string) WorkerConfig {
	var broker []string
	broker = getBrokers(brokers)
	groupID := getenv("KAFKA_GROUP_ID", "bridge-processor")
	topicsCSV := getenv("KAFKA_TOPICS", "events.bridge")
	topics := strings.Split(topicsCSV, ",")
	dlq := getenv("KAFKA_DLQ_TOPIC", "events.dlq")

	concurrency, _ := strconv.Atoi(getenv("PROC_CONCURRENCY", "8"))
	maxRetry, _ := strconv.Atoi(getenv("PROC_MAX_RETRY", "3"))
	backoffMs, _ := strconv.Atoi(getenv("PROC_RETRY_BACKOFF_MS", "800"))

	return WorkerConfig{
		Brokers:        broker,
		GroupID:        groupID,
		Topics:         topics,
		DLQTopic:       dlq,
		Concurrency:    concurrency,
		MaxRetry:       maxRetry,
		RetryBackoffMs: backoffMs,
	}
}

// EOS/AMAX 账户正则表达式
var eosAccountRegex = regexp.MustCompile(`^[a-z1-5.]{1,12}$`)

func IsValidEosAccount(name string) bool {
	// 1. 长度
	if len(name) == 0 || len(name) > 12 {
		return false
	}
	// 2. 格式
	if !eosAccountRegex.MatchString(name) {
		return false
	}
	// 3. 不能以 '.' 开头或结尾，不能有连续的 '..'
	if name[0] == '.' || name[len(name)-1] == '.' || strings.Contains(name, "..") {
		return false
	}
	return true
}

func IsValidEvmAddress(addr string) bool {
	return common.IsHexAddress(addr)
}
