package models

// ContactQueryData 查询联系人请求数据
type ContactQueryData struct {
	Keyword string `json:"keyword"`
	Limit   int    `json:"limit"`
	Offset  int    `json:"offset"`
}

// ContactAddData 添加联系人请求数据
type ContactAddData struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// ContactInfo 联系人信息
type ContactInfo struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	PhoneType int   `json:"phoneType"`
}