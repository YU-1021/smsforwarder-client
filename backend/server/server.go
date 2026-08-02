package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"sms-forwarder-client/client"
	"sms-forwarder-client/config"
	"sms-forwarder-client/models"
)

// Server 本地 HTTP 服务器
type Server struct {
	Port      int
	StaticDir string
	SmsClient *client.SmsClient
	mux       *http.ServeMux
	httpSrv   *http.Server
}

// NewServer 创建服务器实例
func NewServer(port int, staticDir string) *Server {
	s := &Server{
		Port:      port,
		StaticDir: staticDir,
		mux:       http.NewServeMux(),
	}
	s.setupRoutes()
	return s
}

// setupRoutes 注册路由
func (s *Server) setupRoutes() {
	// 静态文件服务（React 前端）
	staticHandler := http.FileServer(http.Dir(s.StaticDir))
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 如果是 API 路径，跳过静态文件处理
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		// 尝试提供静态文件
		path := filepath.Join(s.StaticDir, r.URL.Path)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			// SPA 回退到 index.html
			r.URL.Path = "/"
		}
		staticHandler.ServeHTTP(w, r)
	})

	// API 路由
	s.mux.HandleFunc("/api/config/query", s.handleConfigQuery)
	s.mux.HandleFunc("/api/sms/send", s.handleSmsSend)
	s.mux.HandleFunc("/api/sms/query", s.handleSmsQuery)
	s.mux.HandleFunc("/api/call/query", s.handleCallQuery)
	s.mux.HandleFunc("/api/contact/query", s.handleContactQuery)
	s.mux.HandleFunc("/api/contact/add", s.handleContactAdd)
	s.mux.HandleFunc("/api/battery/query", s.handleBatteryQuery)
	s.mux.HandleFunc("/api/location/query", s.handleLocationQuery)
	s.mux.HandleFunc("/api/wol/send", s.handleWolSend)
	s.mux.HandleFunc("/api/clone/push", s.handleClonePush)
	s.mux.HandleFunc("/api/clone/pull", s.handleClonePull)
	s.mux.HandleFunc("/api/settings", s.handleSettings)
	s.mux.HandleFunc("/api/status", s.handleStatus)
}

// Start 启动 HTTP 服务器
func (s *Server) Start() error {
	addr := fmt.Sprintf("localhost:%d", s.Port)
	s.httpSrv = &http.Server{
		Addr:    addr,
		Handler: corsMiddleware(logMiddleware(s.mux)),
	}
	log.Printf("🚀 SmsForwarder 客户端服务已启动，访问 http://localhost:%d", s.Port)
	return s.httpSrv.ListenAndServe()
}

// Shutdown 优雅关闭服务器
func (s *Server) Shutdown() {
	if s.httpSrv != nil {
		log.Println("正在关闭 HTTP 服务器...")
		s.httpSrv.Close()
	}
}

// UpdateClient 更新客户端连接信息
func (s *Server) UpdateClient(address string, safetyMeasures int, signKey string, timeTolerance int64) {
	s.SmsClient = client.NewSmsClient(address, safetyMeasures, signKey, timeTolerance)
}

// ---- API Handlers ----

func (s *Server) handleConfigQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端地址和密钥")
		return
	}
	cfg, err := s.SmsClient.QueryConfig()
	if err != nil {
		writeError(w, 502, "连接服务端失败: "+err.Error())
		return
	}
	// 保存到历史记录
	cfgData := config.GetCurrent()
	config.AddHistory(config.ServerHistory{
		Address:        cfgData.ServerAddress,
		DeviceMark:     cfg.ExtraDeviceMark,
		SignKey:        cfgData.SignKey,
		SafetyMeasures: cfgData.SafetyMeasures,
	})
	writeJSON(w, 200, cfg)
}

func (s *Server) handleSmsSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	var req models.SmsSendData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求参数错误: "+err.Error())
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.SendSms(&req)
	if err != nil {
		writeError(w, 502, "发送失败: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"result": result})
}

func (s *Server) handleSmsQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	var req models.SmsQueryData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求参数错误: "+err.Error())
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.QuerySms(&req)
	if err != nil {
		writeError(w, 502, "查询失败: "+err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) handleCallQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	var req models.CallQueryData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求参数错误: "+err.Error())
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.QueryCallLog(&req)
	if err != nil {
		writeError(w, 502, "查询失败: "+err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) handleContactQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	var req models.ContactQueryData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求参数错误: "+err.Error())
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.QueryContacts(&req)
	if err != nil {
		writeError(w, 502, "查询失败: "+err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) handleContactAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	var req models.ContactAddData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求参数错误: "+err.Error())
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.AddContact(&req)
	if err != nil {
		writeError(w, 502, "添加失败: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"result": result})
}

func (s *Server) handleBatteryQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.QueryBattery()
	if err != nil {
		writeError(w, 502, "查询失败: "+err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) handleLocationQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.QueryLocation()
	if err != nil {
		writeError(w, 502, "查询失败: "+err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) handleWolSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	var req models.WolData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求参数错误: "+err.Error())
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.SendWol(&req)
	if err != nil {
		writeError(w, 502, "发送失败: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"result": result})
}

func (s *Server) handleClonePush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	var req models.CloneInfo
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求参数错误: "+err.Error())
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.ClonePush(&req)
	if err != nil {
		writeError(w, 502, "推送失败: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"result": result})
}

func (s *Server) handleClonePull(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "仅支持 POST 方法")
		return
	}
	if s.SmsClient == nil {
		writeError(w, 400, "请先配置服务端")
		return
	}
	result, err := s.SmsClient.ClonePull()
	if err != nil {
		writeError(w, 502, "拉取失败: "+err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// 返回当前配置
		cfg := config.GetCurrent()
		histories := config.GetHistories()
		writeJSON(w, 200, map[string]interface{}{
			"current":   cfg,
			"histories": histories,
		})

	case http.MethodPost:
		// 更新配置并连接
		var body struct {
			Address        string `json:"address"`
			SafetyMeasures int    `json:"safetyMeasures"`
			SignKey        string `json:"signKey"`
			TimeTolerance  int64  `json:"timeTolerance"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, 400, "请求参数错误: "+err.Error())
			return
		}
		if body.TimeTolerance == 0 {
			body.TimeTolerance = 600
		}
		// 保存配置
		cfg := config.Config{
			ServerAddress:  body.Address,
			SafetyMeasures: body.SafetyMeasures,
			SignKey:        body.SignKey,
			TimeTolerance:  body.TimeTolerance,
			ServerPort:     config.GetCurrent().ServerPort,
		}
		if err := config.SetCurrent(cfg); err != nil {
			writeError(w, 500, "保存配置失败: "+err.Error())
			return
		}
		// 更新客户端连接
		s.UpdateClient(body.Address, body.SafetyMeasures, body.SignKey, body.TimeTolerance)
		writeJSON(w, 200, map[string]string{"status": "ok"})

	default:
		writeError(w, 405, "仅支持 GET/POST 方法")
	}
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := "disconnected"
	if s.SmsClient != nil {
		status = "configured"
	}
	writeJSON(w, 200, map[string]interface{}{
		"status": status,
		"port":   s.Port,
	})
}

// ---- 辅助函数 ----

func writeJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]interface{}{
		"code":    code,
		"message": msg,
	})
}

// corsMiddleware 跨域中间件（开发时允许前端调试）
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// logMiddleware 请求日志中间件
func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}