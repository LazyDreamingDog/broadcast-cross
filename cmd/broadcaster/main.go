package main

import (
	"broadcast-cross/broadcaster"
	"broadcast-cross/common"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	port := flag.Int("port", 38088, "Port to listen on")
	flag.Parse()

	// 创建并启动广播器
	bc := broadcaster.NewBroadcaster("127.0.0.1", *port)

	if err := bc.Start(); err != nil {
		common.LogError("Broadcaster", "Failed to start server: "+err.Error(), nil)
		os.Exit(1)
	}

	common.LogSuccess("Broadcaster", fmt.Sprintf("Broadcaster is running at http://127.0.0.1:%d", *port))
	fmt.Println("Press Ctrl+C to stop...")

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	common.LogInfo("Broadcaster", "Shutting down...")
}
