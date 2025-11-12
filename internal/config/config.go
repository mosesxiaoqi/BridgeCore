package config

import (
	"fmt"
	"math/big"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Secret Secret
	Public Public
}

type Public struct {
	App struct {
		Env  string `mapstructure:"env"`
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"app"`
	Log struct {
		Level string `yaml:"level"`
	} `yaml:"log"`
	Sentry          Sentry   `mapstructure:"sentry"`
	PProf           PProf    `mapstructure:"pprof"`
	NftApiGateway   string   `mapstructure:"nft_api_gateway"`
	IpfsGateWay     string   `mapstructure:"ipfs_gate_way"`
	IconUrl         string   `mapstructure:"icon_url"`
	AmaxRpc         string   `mapstructure:"amax_rpc"`
	EvaRpc          string   `mapstructure:"eva_rpc"`
	BscRpc          string   `mapstructure:"bsc_rpc"`
	MainChainToken  []string `mapstructure:"main_chain_token"`
	NoticeDetailUrl string   `mapstructure:"notice_detail_url"`
	PaylinklUrl     string   `mapstructure:"paylink_url"`
	WalletNft       []string `mapstructure:"wallet_nft"`
	NestDidNft      []string `mapstructure:"nest_did_nft"`
	SignMessage     string   `mapstructure:"sign_message"`
	Upload          Upload   `mapstructure:"upload"`
	AppUserInfo     string   `mapstructure:"app_user_info"`
	SyncAnchor      bool     `mapstructure:"sync_anchor"`
}

type Upload struct {
	ImageType []string `mapstructure:"image_type"`
	AudioType []string `mapstructure:"audio_type"`
	VideoType []string `mapstructure:"video_type"`
	AuMaxSize int64    `mapstructure:"au_max_size"`
	AvMaxSize int64    `mapstructure:"av_max_size"`
}

type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	Topics  Topics   `mapstructure:"topics"`
	GroupId string   `mapstructure:"groupId"`
}

type Topics struct {
	TicketCancellTopic string `mapstructure:"ticketCancellTopic"`
	VoteTopic          string `mapstructure:"voteTopic"`
}

type AmaxContractConfig struct {
	SignType              string `mapstructure:"sign_type"`
	KmsKeyId              string `mapstructure:"kms_key_id"`
	EncryptSecretKey      string `mapstructure:"encrypt_secret_key"`
	ServerAdmin           string `mapstructure:"server_admin"`
	ServerAdminKey        string `mapstructure:"server_admin_key"`
	OracleAdmin           string `mapstructure:"oracle_admin"`
	OracleAdminKey        string `mapstructure:"oracle_admin_key"`
	SplitAdmin            string `mapstructure:"split_admin"`
	SplitAdminKey         string `mapstructure:"split_admin_key"`
	MarketAdmin           string `mapstructure:"market_admin"`
	MarketAdminKey        string `mapstructure:"market_admin_key"`
	ExecAdmin             string `mapstructure:"exec_admin"`
	ExecAdminKey          string `mapstructure:"exec_admin_key"`
	BridgeAddressAdmin    string `mapstructure:"bridge_address_admin"`
	BridgeAddressAdminKey string `mapstructure:"bridge_address_admin_key"`

	VstarTsAdmin    string `mapstructure:"vstar_ts_admin"`
	VstarTsAdminKey string `mapstructure:"vstar_ts_admin_key"`

	CommonAdmin    string `mapstructure:"common_admin"`
	CommonAdminKey string `mapstructure:"common_admin_key"`

	ActivePublicKeyAdmin    string `mapstructure:"active_public_key_admin"`
	ActivePublicKeyAdminKey string `mapstructure:"active_public_key_admin_key"`

	LotteryOracle   string         `mapstructure:"lottery_oracle"`
	LotteryAdminKey string         `mapstructure:"lottery_admin_key"`
	ContractConfig  ContractConfig `mapstructure:"contract_config"`
	IntervalConfig  IntervalConfig `mapstructure:"interval_config"`
	AddressCount    int64          `mapstructure:"address_count"`
}

type EvaContractConfig struct {
	StartBlock   uint64        `mapstructure:"start_block"`
	ScanBatch    uint64        `mapstructure:"scan_batch"`
	PollInterval time.Duration `mapstructure:"poll_interval"`
	ChainID      *big.Int      `mapstructure:"chain_id"`

	KafkaBrokers     string `mapstructure:"kafka_brokers"`
	Db_dsn           string `mapstructure:"db_dsn"`
	Eva_bridge_pool  string `mapstructure:"eva_bridge_pool"`
	Usdt             string `mapstructure:"usdt"`
	EncryptSecretKey string `mapstructure:"encrypt_secret_key"`
	Signer_1         string `mapstructure:"signer_1"`
	Signer_1_key     string `mapstructure:"signer_1_key"`
	Signer_2         string `mapstructure:"signer_2"`
	Signer_2_key     string `mapstructure:"signer_2_key"`
}

type BscContractConfig struct {
	StartBlock   uint64        `mapstructure:"start_block"`
	ScanBatch    uint64        `mapstructure:"scan_batch"`
	PollInterval time.Duration `mapstructure:"poll_interval"`
	ChainID      *big.Int      `mapstructure:"chain_id"`

	KafkaBrokers    string `mapstructure:"kafka_brokers"`
	Db_dsn          string `mapstructure:"db_dsn"`
	Bsc_bridge_pool string `mapstructure:"eva_bridge_pool"`
	Usdt            string `mapstructure:"usdt"`
}

type ContractConfig struct {
	MiningContract       string `mapstructure:"mining_contract"`
	MallStockContract    string `mapstructure:"mallstock_contract"`
	StarpoolContract     string `mapstructure:"starpool_contract"`
	XstarpoolContract    string `mapstructure:"xstarpool_contract"`
	SongbookContract     string `mapstructure:"songbook_contract"`
	StarFarmContract     string `mapstructure:"star_farm_contract"`
	XStarFarmContract    string `mapstructure:"xstar_farm_contract"`
	StarTaskContract     string `mapstructure:"startask_contract"`
	RealmeContract       string `mapstructure:"realme_contract"`
	TaskNestContract     string `mapstructure:"tasknest_contract"`
	AuditionContract     string `mapstructure:"audition_contract"`
	AuditionStgContract  string `mapstructure:"audition_stg_contract"`
	ManaLotteryContract  string `mapstructure:"mana_lottery_contract"`
	NewbeatContract      string `mapstructure:"newbeat_contract"`
	ChainAddressContract string `mapstructure:"chain_address_contract"`
	ChainChainContract   string `mapstructure:"chain_chain_contract"`
	SplitContract        string `mapstructure:"split_contract"`
	MarketContract       string `mapstructure:"market_contract"`
	ExecContract         string `mapstructure:"exec_contract"`
	ClaimContract        string `mapstructure:"claim_contract"`
}

type IntervalConfig struct {
	MpoolInterval        int64 `mapstructure:"mpool_interval"`
	ListenRewardInterval int64 `mapstructure:"listen_reward_interval"`
	FarmAllotInterval    int64 `mapstructure:"farm_allot_interval"`
}

type StarTaskConfig struct {
	RegTaskId          int64 `mapstructure:"reg_taskid"`
	RegKycTaskId       int64 `mapstructure:"regkyc_taskid"`
	InviteRegKycTaskId int64 `mapstructure:"invite_regkyc_taskid"`
}

type PProf struct {
	Enable bool   `mapstructure:"enbale"`
	Port   string `mapstructure:"port"`
}

type Secret struct {
	Mysql              Mysql              `mapstructure:"mysql"`
	Redis              Redis              `mapstructure:"redis"`
	JwtKey             string             `mapstructure:"jwt_key"`
	PgStarnest         Pgsql              `mapstructure:"pg_starnest"`
	PgAmax             Pgsql              `mapstructure:"pg_amax"`
	PgAmaxEx           Pgsql              `mapstructure:"pg_amax_explorer"`
	PgEva              Pgsql              `mapstructure:"pg_eva"`
	AmaxContractConfig AmaxContractConfig `mapstructure:"amax_contract_config"`
	EvaContractConfig  EvaContractConfig  `mapstructure:"eva_contract_config"`
	BscContractConfig  BscContractConfig  `mapstructure:"bsc_contract_config"`
	HwobsConfig        HwobsConfig        `mapstructure:"hwobs_config"`
	StarTaskConfig     StarTaskConfig     `mapstructure:"starnest_task_config"`
}

type HwobsConfig struct {
	EndPoint string `mapstructure:"endPoint"`
	Bucket   string `mapstructure:"bucket"`
	Url      string `mapstructure:"url"`
	Ak       string `json:"ak"`
	Sk       string `json:"sk"`
}

type Pgsql struct {
	UserName     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Host         string `mapstructure:"host"`
	DataBase     string `mapstructure:"database"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type Jwt struct {
	Secret string `mapstructure:"secret"`
}
type Mysql struct {
	Wallet   MysqlConf `mapstructure:"wallet"`
	Starnest MysqlConf `mapstructure:"starnest"`
	NFT      MysqlConf `mapstructure:"nft"`
}

type MysqlConf struct {
	UserName     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Host         string `mapstructure:"host"`
	Port         uint32 `mapstructure:"port"`
	DataBase     string `mapstructure:"database"`
	LogMode      bool   `mapstructure:"log_mode"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
}

type Redis struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"dbModel"`
	PoolSize int    `mapstructure:"pool_size"`
	MinIdle  int    `mapstructure:"min_idle"`
}

type Sentry struct {
	DNS string `mapstructure:"dns"`
}

var Manager = &configManager{}

type configManager struct {
	Config Config
}

func (c *configManager) Init(configFilePtr, secretFilePtr *string) {
	c.Config = Config{
		Secret: Secret{},
		Public: Public{},
	}
	c.loadConfig(configFilePtr, secretFilePtr)
}

func (c *configManager) loadConfig(configFilePtr, secretFilePtr *string) {
	public := viper.New()
	secret := viper.New()

	if configFilePtr == nil {
		public.SetConfigFile("./config/config.yaml")
	} else {
		public.SetConfigFile(*configFilePtr)
	}

	if secretFilePtr == nil {
		secret.SetConfigFile("./secret/secret.yaml")
	} else {
		secret.SetConfigFile(*secretFilePtr)
	}

	public.SetConfigType("yaml")
	if err := public.ReadInConfig(); err != nil {
		fmt.Println(err)
	}
	if err := public.Unmarshal(&c.Config.Public); err != nil {
		fmt.Println(err)
	}

	secret.SetConfigType("yaml")
	_ = secret.ReadInConfig()
	_ = secret.Unmarshal(&c.Config.Secret)
	//publicKey, err := loadPublicKey("./secret/public.pem")
	//if err != nil {
	//	fmt.Errorf("私钥加载失败: %w", err)
	//}
	//privateKey, err := loadPrivateKey("./secret/private.pem")
	//// 验证密钥匹配
	//if !publicKey.Equal(&privateKey.PublicKey) {
	//	fmt.Errorf("公私钥不匹配")
	//}
	//c.Config.PaylinkPri = privateKey
	//c.Config.PaylinkPub = publicKey
}

//// 从文件加载公钥
//func loadPublicKey(filename string) (*ecdsa.PublicKey, error) {
//	data, err := os.ReadFile(filename)
//	if err != nil {
//		return nil, fmt.Errorf("读取公钥文件失败: %v", err)
//	}
//
//	//block, _ := pem.Decode(data)
//	//if block == nil {
//	//	return nil, fmt.Errorf("PEM解码失败")
//	//}
//
//	pub, err := x509.ParsePKIXPublicKey(data)
//	if err != nil {
//		return nil, fmt.Errorf("解析公钥失败: %v", err)
//	}
//
//	return pub.(*ecdsa.PublicKey), nil
//}
//
//// 从文件加载私钥
//func loadPrivateKey(filename string) (*ecdsa.PrivateKey, error) {
//	data, err := os.ReadFile(filename)
//	if err != nil {
//		return nil, fmt.Errorf("读取私钥文件失败: %v", err)
//	}
//
//	//block, _ := pem.Decode(data)
//	//if block == nil {
//	//	return nil, fmt.Errorf("PEM解码失败")
//	//}
//
//	return x509.ParseECPrivateKey(data)
//}
