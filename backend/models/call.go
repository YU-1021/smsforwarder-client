package models

// CallQueryData 查询通话记录请求数据
type CallQueryData struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
}

// CallInfo 通话记录
type CallInfo struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Number      string `json:"number"`
	Date        int64  `json:"date"`
	Duration    int    `json:"duration"`
	Type        int    `json:"type"` // 1=incoming, 2=outgoing, 3=missed
}