package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"sms-forwarder-client/config"
	"sms-forwarder-client/server"
	"sms-forwarder-client/service"
)

//go:embed dist/*
var staticFiles embed.FS

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// 解析命令行参数
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			if err := service.InstallService(); err != nil {
				log.Fatalf("安装服务失败: %v", err)
			}
			return
		case "remove", "uninstall":
			if err := service.RemoveService(); err != nil {
				log.Fatalf("卸载服务失败: %v", err)
			}
			return
		case "start":
			if err := service.StartService(); err != nil {
				log.Fatalf("启动服务失败: %v", err)
			}
			return
		case "stop":
			if err := service.StopService(); err != nil {
				log.Fatalf("停止服务失败: %v", err)
			}
			return
		case "run":
			// 前台运行
			run()
			return
		case "help", "--help", "-h":
			printHelp()
			return
		}
	}

	// 默认：作为 Windows 服务运行
	// 如果不在服务环境，则前台运行
	if err := service.RunService(run, shutdown); err != nil {
		log.Fatalf("服务运行失败: %v", err)
	}
}

var srv *server.Server

func run() {
	// 加载配置
	if err := config.Load(); err != nil {
		log.Printf("加载配置失败，使用默认配置: %v", err)
	}

	cfg := config.GetCurrent()

	// 提取静态文件到临时目录
	staticDir := extractStaticFiles()

	// 创建服务器
	srv = server.NewServer(cfg.ServerPort, staticDir)

	// 如果有服务端地址配置，初始化客户端连接
	if cfg.ServerAddress != "" && cfg.ServerAddress != "http://192.168.1.100:9090" {
		srv.UpdateClient(cfg.ServerAddress, cfg.SafetyMeasures, cfg.SignKey, cfg.TimeTolerance)
		log.Printf("已配置服务端: %s (安全模式: %d)", cfg.ServerAddress, cfg.SafetyMeasures)
	}

	// 启动 HTTP 服务器
	if err := srv.Start(); err != nil {
		log.Fatalf("HTTP 服务器启动失败: %v", err)
	}
}

func shutdown() {
	if srv != nil {
		srv.Shutdown()
	}
	log.Println("服务已停止")
}

func printHelp() {
	log.Println("SmsForwarder 主动控制·客户端 - Windows 服务版")
	log.Println("")
	log.Println("用法: SmsForwarderClient.exe [命令]")
	log.Println("")
	log.Println("命令:")
	log.Println("  install     安装为 Windows 服务（自动启动）")
	log.Println("  remove      卸载 Windows 服务")
	log.Println("  start       启动服务")
	log.Println("  stop        停止服务")
	log.Println("  run         前台运行（调试用）")
	log.Println("  help        显示帮助信息")
	log.Println("")
	log.Println("无参数：自动检测服务环境，服务模式下以服务运行，否则前台运行")
	log.Println("访问 http://localhost:5432 使用客户端")
}

// extractStaticFiles 将嵌入的静态文件提取到临时目录
func extractStaticFiles() string {
	tmpDir := filepath.Join(os.TempDir(), "sms-forwarder-client-web")
	os.RemoveAll(tmpDir)

	// 从嵌入的 dist 目录读取文件
	err := fs.WalkDir(staticFiles, "dist", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relPath := path[len("dist/"):]
		targetPath := filepath.Join(tmpDir, relPath)

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0755)
		}

		data, err := staticFiles.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(targetPath, data, 0644)
	})
	if err != nil {
		log.Printf("警告: 提取静态文件失败: %v，尝试使用内置目录", err)
		// 回退到本地 dist 目录
		localDist := "dist"
		if _, err := os.Stat(localDist); err == nil {
			return localDist
		}
		// 再回退到可执行文件同目录下的 dist
		exeDir := filepath.Dir(os.Args[0])
		exeDist := filepath.Join(exeDir, "dist")
		if _, err := os.Stat(exeDist); err == nil {
			return exeDist
		}
		log.Fatal("无法找到静态文件目录，请确保 dist 目录存在")
	}

	return tmpDir
}