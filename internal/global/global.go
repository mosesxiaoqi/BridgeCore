package global

import (
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/core/pgsql"
	"eva-bridge-evm-go/internal/core/redis"
	"eva-bridge-evm-go/internal/log"
	"strings"
)

var (
	LanguageMap          = make(map[string]int)
	MainChainMap         map[string]string
	ContracPrivateKeyMap = make(map[string]string)
	ErrorCodeMap         = make(map[int]map[string]string) // code -> lang -> msg
	AmaxRpc              string
	HwUrl                string
	HwUrlAdmin           string // 管理后台上传的
	ImageTypes           = make(map[string]struct{})
	AuTypes              = make(map[string]struct{})
	AvTypes              = make(map[string]struct{})
	StarActMap           = make(map[int64]ActConfig)
)

type ActConfig struct {
	ActivityId   int64  `json:"activity_id"`   // 活动 id
	ActivityName string `json:"activity_name"` // 活动名称
}

func Init() {
	// 配置初始化
	config.Manager.Init(nil, nil)

	// 日志初始化
	if err := log.Init(config.Manager.Config.Public.Log.Level, "eva-bridge-evm-go"); err != nil {
		log.Logger.Errorf("log init err: %s", err.Error())
	}

	// 数据库初始化
	//mysql.MysqlInit()
	pgsql.PgInit()
	pgsql.PgInitDB()
	redis.Init(
		config.Manager.Config.Secret.Redis.Host,
		config.Manager.Config.Secret.Redis.Port,
		config.Manager.Config.Secret.Redis.Password,
		config.Manager.Config.Secret.Redis.DB,
		config.Manager.Config.Secret.Redis.PoolSize,
		config.Manager.Config.Secret.Redis.MinIdle)

	// hwobs client init
	//HwUrl = fmt.Sprintf("https://%s.%s", config.Manager.Config.Secret.HwobsConfig.Bucket, config.Manager.Config.Secret.HwobsConfig.EndPoint)
	//HwUrlAdmin = config.Manager.Config.Secret.HwobsConfig.Url
	//hwobs.ObsInit()

	// errcode init
	errcodeInit()

	LanguageMap = map[string]int{
		"zh_CN":      1,
		"en_US":      2,
		"zh_TW":      3, // 中文繁体
		"ja_JA":      4, // 日文
		"ko_KO":      5, // 韩文
		"th_TH":      6, // 泰文
		"zh_CN_mini": 7, // 泰文
	}

	AmaxRpc = config.Manager.Config.Public.AmaxRpc
	// 合约账号对应的加密私钥
	contractConfig := config.Manager.Config.Secret.AmaxContractConfig
	keyMap(contractConfig)
	evacontractConfig := config.Manager.Config.Secret.EvaContractConfig
	keyMap2(evacontractConfig)

	mainChainToken := config.Manager.Config.Public.MainChainToken

	MainChainMap = make(map[string]string)
	if len(mainChainToken) == 0 {
		MainChainMap["amax"] = "amax"
	}

	for _, v := range mainChainToken {
		chains := strings.Split(v, ":")
		if len(chains) == 2 {
			if _, ok := MainChainMap[chains[0]]; !ok {
				MainChainMap[chains[0]] = chains[1]
			}
		}
	}

	uploadInit()

	StarActMap = map[int64]ActConfig{
		2: {
			ActivityId:   1001,
			ActivityName: "MusicAudition",
		},
		3: {
			ActivityId:   1002,
			ActivityName: "SNN舞蹈大赛",
		},
	}

	// test
	//StarActMap = map[int64]ActConfig{
	//	0: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//	25: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//	26: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//	27: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//	33: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//	34: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//	35: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//	36: {
	//		ActivityId:   1001,
	//		ActivityName: "Audition TEST",
	//	},
	//}
}

func keyMap(contractConfig config.AmaxContractConfig) {

	if _, ok := ContracPrivateKeyMap[contractConfig.SplitAdmin]; !ok {
		ContracPrivateKeyMap[contractConfig.SplitAdmin] = contractConfig.SplitAdminKey
	}
	if _, ok := ContracPrivateKeyMap[contractConfig.MarketAdmin]; !ok {
		ContracPrivateKeyMap[contractConfig.MarketAdmin] = contractConfig.MarketAdminKey
	}
}

func keyMap2(contractConfig config.EvaContractConfig) {

	addKey := func(signer, key string) {
		if signer == "" || key == "" {
			return
		}
		if _, ok := ContracPrivateKeyMap[signer]; !ok {
			ContracPrivateKeyMap[signer] = key
		}
	}

	addKey(contractConfig.Signer_1, contractConfig.Signer_1_key)
	addKey(contractConfig.Signer_2, contractConfig.Signer_2_key)
}

func uploadInit() {
	imageType := config.Manager.Config.Public.Upload.ImageType
	auType := config.Manager.Config.Public.Upload.AudioType
	avType := config.Manager.Config.Public.Upload.VideoType

	for _, v := range imageType {
		if _, ok := ImageTypes[v]; !ok {
			ImageTypes[v] = struct{}{}
		}
	}

	for _, v := range auType {
		if _, ok := AuTypes[v]; !ok {
			AuTypes[v] = struct{}{}
		}
	}

	for _, v := range avType {
		if _, ok := AvTypes[v]; !ok {
			AvTypes[v] = struct{}{}
		}
	}
}

func InitActKey(commonAdmKey, actAdmin string) {
	if _, ok := ContracPrivateKeyMap[actAdmin]; !ok {
		ContracPrivateKeyMap[actAdmin] = commonAdmKey
	}
}
