package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"time"
)

// CalcSign 计算 HmacSHA256 签名
// 算法：URLEncode(Base64(HmacSHA256(timestamp + "\n" + secretKey)))
// 与 Android 端 HttpServerUtils.calcSign() 完全一致
func CalcSign(timestamp string, secretKey string) string {
	stringToSign := timestamp + "\n" + secretKey
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(stringToSign))
	signData := mac.Sum(nil)
	signBase64 := base64.StdEncoding.EncodeToString(signData)
	return url.QueryEscape(signBase64)
}

// CheckSign 校验签名（含时间戳容差校验）
// 与 Android 端 HttpServerUtils.checkSign() 对应
func CheckSign(timestamp int64, sign string, secretKey string, timeTolerance int64) bool {
	if secretKey == "" {
		return true
	}
	if sign == "" {
		return false
	}
	// 校验时间戳容差（毫秒）
	now := time.Now().UnixMilli()
	diff := now - timestamp
	if diff < 0 {
		diff = -diff
	}
	if diff > timeTolerance*1000 {
		return false
	}
	expected := CalcSign(formatTimestamp(timestamp), secretKey)
	return expected == sign
}

func formatTimestamp(ts int64) string {
	return fmt.Sprintf("%d", ts)
}