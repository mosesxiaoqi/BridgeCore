# eva-bridge-evm-go

evmchain bridge golang

## 📂 配置文件结构

配置文件存放在 `config/`和 `secret/`目录下：

```
config/
└── config.yaml
|
secret/
└── secret.yaml
```

## 1. secret.yaml

用于配置数据库连接、合约参数及密钥信息。

### **1.1 数据库配置**

```yaml
pg_evm: # 业务扫链表，
  host:
  username:
  password:
  database:
```

> 用于指定 EVM 主网所使用的 PostgreSQL 数据库, 三个配置相同。

---

### **1.2 EVM 合约配置**

```yaml
eva_contract_config:
  start_block:              # 当前 主网区块高度
  chain_id:             # 主网链 ID
  kafka_brokers:    # Kafka 实际配置地址
  db_dsn: "postgres://eva_user:pwd@127.0.0.1:5432/eva_db?sslmode=disable"
  eva_bridge_pool: #更换成主网的地址
  usdt: #更换成主网的地址
  # 加密私钥的密钥,这里配置用来调用合约的多签的三个地址
  encrypt_secret_key: ""
  signer_1: ""
  signer_1_key: ""
  signer_2: ""
  signer_2_key: ""
```

---

### **1.3 BSC 合约配置**

```yaml
bsc_contract_config:
  start_block:             # 当前 BSC 主网区块高度
  chain_id:                # BSC 主网链 ID
  kafka_brokers:   # Kafka 实际配置地址
  db_dsn: "postgres://bsc_user:pwd@127.0.0.1:5432/bsc_db?sslmode=disable"
  bsc_bridge_pool: #更换成主网的地址
  usdt: #更换成主网的地址
```

---

### **1.4 EOS合约配置**

```yaml
amax_contract_config:
  oracle_admin:      # Oracle 管理账户
  oracle_admin_key:   # Oracle 账户私钥
  claim_contract:       # EOS 主网合约部署账户
```

## 2. config.yaml

用于配置各链的 RPC 节点。

```yaml
eva_rpc:
bsc_rpc:
