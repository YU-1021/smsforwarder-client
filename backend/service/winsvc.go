package service

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/eventlog"
	"golang.org/x/sys/windows/svc/mgr"
)

const ServiceName = "SmsForwarderClient"

// RunService 以 Windows 服务方式运行
func RunService(start func(), stop func()) error {
	// 检查是否在服务环境中运行
	inService, err := svc.IsWindowsService()
	if err != nil {
		return err
	}

	if inService {
		return svc.Run(ServiceName, &handler{start: start, stop: stop})
	}

	// 前台运行（调试模式）
	log.Println("以前台模式运行（非服务模式）")
	start()

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-quit

	stop()
	return nil
}

// InstallService 安装 Windows 服务
func InstallService() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.CreateService(
		ServiceName,
		exePath,
		mgr.Config{
			DisplayName: "SmsForwarder 客户端",
			Description: "SmsForwarder 主动控制客户端 - 通过浏览器远程管理 Android 短信转发器",
			StartType:   mgr.StartAutomatic, // 自动启动
		},
	)
	if err != nil {
		return err
	}
	defer s.Close()

	// 配置服务恢复选项（失败时自动重启）
	if err := s.SetRecoveryActions(
		[]mgr.RecoveryAction{
			{Type: mgr.ServiceRestart, Delay: 10 * 1000}, // 第一次失败：10秒后重启
			{Type: mgr.ServiceRestart, Delay: 30 * 1000}, // 第二次失败：30秒后重启
			{Type: mgr.ServiceRestart, Delay: 60 * 1000}, // 后续失败：60秒后重启
		},
		86400, // 重置计数周期（秒）
	); err != nil {
		log.Printf("警告: 设置服务恢复选项失败: %v", err)
	}

	// 开启事件日志
	eventlog.InstallAsEventCreate(ServiceName, eventlog.Error|eventlog.Warning|eventlog.Info)
	log.Printf("✅ 服务 '%s' 已安装成功", ServiceName)
	log.Printf("   启动服务: sc start %s", ServiceName)
	log.Printf("   停止服务: sc stop %s", ServiceName)
	log.Printf("   卸载服务: sc delete %s", ServiceName)
	return nil
}

// RemoveService 卸载 Windows 服务
func RemoveService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
	if err != nil {
		return err
	}
	defer s.Close()

	// 先停止服务
	_, err = s.Control(svc.Stop)
	if err != nil {
		log.Printf("警告: 停止服务失败（可能未运行）: %v", err)
	}

	if err := s.Delete(); err != nil {
		return err
	}

	eventlog.Remove(ServiceName)
	log.Printf("✅ 服务 '%s' 已卸载", ServiceName)
	return nil
}

// StartService 启动服务
func StartService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
	if err != nil {
		return err
	}
	defer s.Close()

	if err := s.Start(); err != nil {
		return err
	}
	log.Printf("✅ 服务 '%s' 已启动", ServiceName)
	return nil
}

// StopService 停止服务
func StopService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(ServiceName)
	if err != nil {
		return err
	}
	defer s.Close()

	_, err = s.Control(svc.Stop)
	if err != nil {
		return err
	}
	log.Printf("✅ 服务 '%s' 已停止", ServiceName)
	return nil
}

// handler 实现 svc.Handler 接口
type handler struct {
	start func()
	stop  func()
}

func (h *handler) Execute(args []string, requests <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown

	changes <- svc.Status{State: svc.StartPending}

	// 启动服务
	go h.start()

	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

	for {
		select {
		case c := <-requests:
			switch c.Cmd {
			case svc.Interrogate:
				changes <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				changes <- svc.Status{State: svc.StopPending}
				h.stop()
				return false, 0
			}
		}
	}
}