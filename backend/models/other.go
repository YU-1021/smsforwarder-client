package models

// BatteryData 电池信息
type BatteryData struct {
	Level      int     `json:"level"`      // 电量百分比 0-100
	Temperature float64 `json:"temperature"` // 温度(℃)
	Status     string  `json:"status"`     // charging/discharging/full
	Voltage    float64 `json:"voltage"`    // 电压(V)
}

// LocationData 定位信息
type LocationData struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address"`
	Timestamp int64   `json:"timestamp"`
}

// WolData WOL 唤醒请求数据
type WolData struct {
	MacAddress    string `json:"macAddress"`
	BroadcastAddr string `json:"broadcastAddr"`
	Port          int    `json:"port"`
}

// EmptyData 空请求体
type EmptyData struct{}

// CloneInfo 一键克隆数据
type CloneInfo struct {
	VersionCode int64         `json:"versionCode"`
	VersionName string        `json:"versionName"`
	Settings    string        `json:"settings"`
	SenderList  []interface{} `json:"senderList"`
	RuleList    []interface{} `json:"ruleList"`
	FrpcList    []interface{} `json:"frpcList"`
	TaskList    []interface{} `json:"taskList"`
}