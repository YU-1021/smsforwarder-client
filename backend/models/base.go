package models

// BaseRequest 统一请求体，与 Android 端 BaseRequest 对应
type BaseRequest[T any] struct {
	Data      T      `json:"data"`
	Timestamp int64  `json:"timestamp"`
	Sign      string `json:"sign,omitempty"`
}

// BaseResponse 统一响应体，与 Android 端 BaseResponse 对应
type BaseResponse[T any] struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	Data      T      `json:"data,omitempty"`
	Timestamp int64  `json:"timestamp"`
	Sign      string `json:"sign,omitempty"`
}

// GenericResponse 用于未知类型反序列化
type GenericResponse = BaseResponse[any]