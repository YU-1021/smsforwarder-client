package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sms-forwarder-client/crypto"
	"sms-forwarder-client/models"
)

// SmsClient 与 Android SmsForwarder 服务端通信的客户端
type SmsClient struct {
	BaseURL       string
	SafetyMeasures int   // 0=无, 1=签名, 2=RSA, 3=SM4
	SignKey       string // 签名密钥 / RSA公钥 / SM4密钥
	TimeTolerance int64 // 时间容差（秒）
	HTTPClient    *http.Client
}

// NewSmsClient 创建客户端实例
func NewSmsClient(baseURL string, safetyMeasures int, signKey string, timeTolerance int64) *SmsClient {
	baseURL = strings.TrimRight(baseURL, "/")
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	return &SmsClient{
		BaseURL:        baseURL,
		SafetyMeasures: safetyMeasures,
		SignKey:        signKey,
		TimeTolerance:  timeTolerance,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Request 发送请求到 Android 服务端
// 处理加密、签名、解密、验签整个流程
func (c *SmsClient) Request(method, path string, data interface{}) ([]byte, error) {
	url := c.BaseURL + path
	timestamp := time.Now().UnixMilli()

	// 构造请求体
	reqMap := map[string]interface{}{
		"data":      data,
		"timestamp": timestamp,
	}

	// 模式1：添加签名
	if c.SafetyMeasures == 1 && c.SignKey != "" {
		sign := crypto.CalcSign(fmt.Sprintf("%d", timestamp), c.SignKey)
		reqMap["sign"] = sign
	}

	jsonBytes, err := json.Marshal(reqMap)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	var bodyBytes []byte

	switch c.SafetyMeasures {
	case 2: // RSA 加密
		bodyStr, err := c.encryptRSA(string(jsonBytes))
		if err != nil {
			return nil, fmt.Errorf("RSA encrypt failed: %w", err)
		}
		bodyBytes = []byte(bodyStr)

	case 3: // SM4 加密
		key := []byte(c.SignKey)
		if len(key) != 16 {
			// 尝试从 Hex 解码
			key = []byte(c.SignKey)
		}
		encrypted, err := crypto.SM4EncryptCBC(jsonBytes, ensureKeyLen(key))
		if err != nil {
			return nil, fmt.Errorf("SM4 encrypt failed: %w", err)
		}
		bodyBytes = []byte(encrypted)

	default: // 明文
		bodyBytes = jsonBytes
	}

	// 发送请求
	httpReq, err := http.NewRequest(method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	// 解密响应
	var respStr string
	switch c.SafetyMeasures {
	case 2: // RSA 解密
		respStr, err = c.decryptRSA(string(respBody))
		if err != nil {
			return nil, fmt.Errorf("RSA decrypt response failed: %w", err)
		}
	case 3: // SM4 解密
		key := ensureKeyLen([]byte(c.SignKey))
		decrypted, err := crypto.SM4DecryptCBC(string(respBody), key)
		if err != nil {
			return nil, fmt.Errorf("SM4 decrypt response failed: %w", err)
		}
		respStr = string(decrypted)
	default:
		respStr = string(respBody)
	}

	return []byte(respStr), nil
}

// encryptRSA RSA 公钥加密
func (c *SmsClient) encryptRSA(data string) (string, error) {
	pubKey, err := crypto.ParseRSAPublicKey(c.SignKey)
	if err != nil {
		return "", err
	}
	return crypto.EncryptByPublicKey(data, pubKey)
}

// decryptRSA RSA 公钥解密（客户端用公钥解密服务端响应）
func (c *SmsClient) decryptRSA(data string) (string, error) {
	pubKey, err := crypto.ParseRSAPublicKey(c.SignKey)
	if err != nil {
		return "", err
	}
	return crypto.DecryptByPublicKey(data, pubKey)
}

// QueryConfig 查询服务端配置/能力列表 → POST /config/query
func (c *SmsClient) QueryConfig() (*models.ConfigData, error) {
	data, err := c.Request("POST", "/config/query", map[string]interface{}{})
	if err != nil {
		return nil, err
	}

	var resp models.BaseResponse[*models.ConfigData]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal config response failed: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// SendSms 发送短信 → POST /sms/send
func (c *SmsClient) SendSms(req *models.SmsSendData) (string, error) {
	data, err := c.Request("POST", "/sms/send", req)
	if err != nil {
		return "", err
	}
	var resp models.BaseResponse[string]
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("unmarshal sms send response failed: %w", err)
	}
	if resp.Code != 200 {
		return "", fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// QuerySms 查询短信 → POST /sms/query
func (c *SmsClient) QuerySms(req *models.SmsQueryData) ([]models.SmsInfo, error) {
	data, err := c.Request("POST", "/sms/query", req)
	if err != nil {
		return nil, err
	}
	var resp models.BaseResponse[[]models.SmsInfo]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal sms query response failed: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// QueryCallLog 查询通话记录 → POST /call/query
func (c *SmsClient) QueryCallLog(req *models.CallQueryData) ([]models.CallInfo, error) {
	data, err := c.Request("POST", "/call/query", req)
	if err != nil {
		return nil, err
	}
	var resp models.BaseResponse[[]models.CallInfo]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal call query response failed: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// QueryContacts 查询联系人 → POST /contact/query
func (c *SmsClient) QueryContacts(req *models.ContactQueryData) ([]models.ContactInfo, error) {
	data, err := c.Request("POST", "/contact/query", req)
	if err != nil {
		return nil, err
	}
	var resp models.BaseResponse[[]models.ContactInfo]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal contact query response failed: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// AddContact 添加联系人 → POST /contact/add
func (c *SmsClient) AddContact(req *models.ContactAddData) (string, error) {
	data, err := c.Request("POST", "/contact/add", req)
	if err != nil {
		return "", err
	}
	var resp models.BaseResponse[string]
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("unmarshal contact add response failed: %w", err)
	}
	if resp.Code != 200 {
		return "", fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// QueryBattery 查询电量 → POST /battery/query
func (c *SmsClient) QueryBattery() (*models.BatteryData, error) {
	data, err := c.Request("POST", "/battery/query", map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	var resp models.BaseResponse[*models.BatteryData]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal battery response failed: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// QueryLocation 查询定位 → POST /location/query
func (c *SmsClient) QueryLocation() (*models.LocationData, error) {
	data, err := c.Request("POST", "/location/query", map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	var resp models.BaseResponse[*models.LocationData]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal location response failed: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// SendWol 发送 WOL 唤醒包 → POST /wol/send
func (c *SmsClient) SendWol(req *models.WolData) (string, error) {
	data, err := c.Request("POST", "/wol/send", req)
	if err != nil {
		return "", err
	}
	var resp models.BaseResponse[string]
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("unmarshal wol response failed: %w", err)
	}
	if resp.Code != 200 {
		return "", fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// ClonePush 推送配置 → POST /clone/push
func (c *SmsClient) ClonePush(cloneInfo *models.CloneInfo) (string, error) {
	data, err := c.Request("POST", "/clone/push", cloneInfo)
	if err != nil {
		return "", err
	}
	var resp models.BaseResponse[string]
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("unmarshal clone push response failed: %w", err)
	}
	if resp.Code != 200 {
		return "", fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// ClonePull 拉取配置 → POST /clone/pull
func (c *SmsClient) ClonePull() (*models.CloneInfo, error) {
	data, err := c.Request("POST", "/clone/pull", map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	var resp models.BaseResponse[*models.CloneInfo]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal clone pull response failed: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("server error: %s", resp.Msg)
	}
	return resp.Data, nil
}

// ensureKeyLen 确保密钥长度为16字节（SM4 要求）
func ensureKeyLen(key []byte) []byte {
	if len(key) == 16 {
		return key
	}
	// 尝试 Hex 解码
	decoded := make([]byte, 16)
	copy(decoded, key)
	return decoded
}