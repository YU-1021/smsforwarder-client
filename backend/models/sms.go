package models

// SmsSendData 发送短信请求数据
type SmsSendData struct {
	SimSlot     int      `json:"simSlot"`     // 1=SIM1, 2=SIM2
	PhoneNumbers []string `json:"phoneNumbers"` // 接收号码列表
	MsgContent  string   `json:"msgContent"`  // 短信内容
}

// SmsQueryData 查询短信请求数据
type SmsQueryData struct {
	Type     string `json:"type"`     // all/inbox/sent
	PageNum  int    `json:"pageNum"`  // 页码
	PageSize int    `json:"pageSize"` // 每页条数
	Keyword  string `json:"keyword"`  // 关键词搜索
}

// SmsInfo 短信记录
type SmsInfo struct {
	Id          int    `json:"id"`
	Address     string `json:"address"`
	Body        string `json:"body"`
	Date        int64  `json:"date"`
	Type        int    `json:"type"` // 1=inbox, 2=sent
	SimSlot     int    `json:"simSlot"`
	SimDisplay  string `json:"simDisplay"`
}