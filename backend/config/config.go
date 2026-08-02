package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Config 客户端配置
type Config struct {
	ServerAddress   string `json:"serverAddress"`   // Android 服务端地址
	SafetyMeasures  int    `json:"safetyMeasures"`  // 0=无, 1=签名, 2=RSA, 3=SM4
	SignKey         string `json:"signKey"`          // 签名密钥/RSA公钥/SM4密钥
	TimeTolerance   int64  `json:"timeTolerance"`   // 时间容差（秒），默认600
	ServerPort      int    `json:"serverPort"`       // 本地监听端口，默认5432
}

// ServerHistory 历史记录条目
type ServerHistory struct {
	Address        string `json:"address"`
	DeviceMark     string `json:"deviceMark"`
	SignKey        string `json:"signKey"`
	SafetyMeasures int    `json:"safetyMeasures"`
}

// AppConfig 完整应用配置
type AppConfig struct {
	Current   Config          `json:"current"`
	Histories []ServerHistory `json:"histories"`
}

var (
	cfg     AppConfig
	cfgLock sync.RWMutex
	cfgPath string
)

// GetConfigPath 获取配置文件路径
func GetConfigPath() string {
	if cfgPath != "" {
		return cfgPath
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = filepath.Join(os.Getenv("HOME"), ".config")
	}
	dir := filepath.Join(appData, "SmsForwarderClient")
	os.MkdirAll(dir, 0755)
	cfgPath = filepath.Join(dir, "config.json")
	return cfgPath
}

// SetConfigPath 设置配置文件路径（用于测试）
func SetConfigPath(path string) {
	cfgPath = path
}

// Load 加载配置
func Load() error {
	cfgLock.Lock()
	defer cfgLock.Unlock()

	path := GetConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// 默认配置
			cfg = AppConfig{
				Current: Config{
					ServerAddress:  "http://192.168.1.100:9090",
					SafetyMeasures: 0,
					TimeTolerance:  600,
					ServerPort:     5432,
				},
			}
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &cfg)
}

// Save 保存配置
func Save() error {
	cfgLock.Lock()
	defer cfgLock.Unlock()

	path := GetConfigPath()
	dir := filepath.Dir(path)
	os.MkdirAll(dir, 0755)

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// GetCurrent 获取当前配置
func GetCurrent() Config {
	cfgLock.RLock()
	defer cfgLock.RUnlock()
	return cfg.Current
}

// SetCurrent 设置当前配置
func SetCurrent(c Config) error {
	cfgLock.Lock()
	cfg.Current = c
	cfgLock.Unlock()
	return Save()
}

// GetHistories 获取历史记录
func GetHistories() []ServerHistory {
	cfgLock.RLock()
	defer cfgLock.RUnlock()
	result := make([]ServerHistory, len(cfg.Histories))
	copy(result, cfg.Histories)
	return result
}

// AddHistory 添加历史记录
func AddHistory(h ServerHistory) error {
	cfgLock.Lock()
	defer cfgLock.Unlock()

	// 去重：如果已存在相同地址，移除旧记录
	for i, v := range cfg.Histories {
		if v.Address == h.Address {
			cfg.Histories = append(cfg.Histories[:i], cfg.Histories[i+1:]...)
			break
		}
	}
	// 插入到最前面
	cfg.Histories = append([]ServerHistory{h}, cfg.Histories...)
	// 最多保留20条
	if len(cfg.Histories) > 20 {
		cfg.Histories = cfg.Histories[:20]
	}
	return saveLocked()
}

func saveLocked() error {
	path := GetConfigPath()
	dir := filepath.Dir(path)
	os.MkdirAll(dir, 0755)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ClearHistories 清空历史记录
func ClearHistories() error {
	cfgLock.Lock()
	cfg.Histories = nil
	cfgLock.Unlock()
	return Save()
}