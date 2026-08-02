package models

// SimInfo SIM 卡信息
type SimInfo struct {
	SimSlotIndex    int    `json:"simSlotIndex"`
	MSubscriptionId int    `json:"mSubscriptionId"`
	CarrierName     string `json:"carrierName"`
	DisplayNumber   string `json:"displayNumber"`
	Imsi            string `json:"imsi"`
}

// ConfigData 服务端配置/能力列表，与 Android 端 ConfigData 对应
type ConfigData struct {
	EnableApiClone      bool       `json:"enableApiClone"`
	EnableApiSmsSend    bool       `json:"enableApiSmsSend"`
	EnableApiSmsQuery   bool       `json:"enableApiSmsQuery"`
	EnableApiCallQuery  bool       `json:"enableApiCallQuery"`
	EnableApiContactQry bool       `json:"enableApiContactQuery"`
	EnableApiContactAdd bool       `json:"enableApiContactAdd"`
	EnableApiBatteryQry bool       `json:"enableApiBatteryQuery"`
	EnableApiWol        bool       `json:"enableApiWol"`
	EnableApiLocation   bool       `json:"enableApiLocation"`
	ExtraDeviceMark     string     `json:"extraDeviceMark"`
	ExtraSim1           string     `json:"extraSim1"`
	ExtraSim2           string     `json:"extraSim2"`
	SimInfoList         []SimInfo  `json:"simInfoList"`
	VersionCode         int64      `json:"versionCode"`
	VersionName         string     `json:"versionName"`
}