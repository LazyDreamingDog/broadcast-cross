package common

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
)

// GenerateTxHash 生成交易哈希
// 基于链ID、时间戳、随机数、发送方、接收方、数量生成唯一哈希
func GenerateTxHash(chainID int, timestamp time.Time, nonce uint64, sender, receiver string, amount uint64) string {
	data := fmt.Sprintf("%d-%d-%d-%s-%s-%d",
		chainID,
		timestamp.UnixNano(),
		nonce,
		sender,
		receiver,
		amount,
	)

	hash := sha256.Sum256([]byte(data))
	// 添加0x前缀，符合以太坊交易哈希格式
	return "0x" + hex.EncodeToString(hash[:])
}

// GenerateMessageID 生成消息唯一ID
func GenerateMessageID() string {
	return uuid.New().String()
}

// SerializeMessage 序列化消息为JSON
func SerializeMessage(msg interface{}) ([]byte, error) {
	return json.Marshal(msg)
}

// DeserializeMessage 反序列化JSON消息
func DeserializeMessage(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// ANSI Color Codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorCyan   = "\033[36m"
	ColorBold   = "\033[1m"
)

// LogInfo 信息日志
func LogInfo(component, message string) {
	log.Printf("%s[INFO]%s [%s] %s\n", ColorCyan, ColorReset, component, message)
	os.Stdout.Sync()
}

// LogError 错误日志
func LogError(component, message string, err error) {
	if err != nil {
		log.Printf("%s[ERROR]%s [%s] %s: %v\n", ColorRed, ColorReset, component, message, err)
	} else {
		log.Printf("%s[ERROR]%s [%s] %s\n", ColorRed, ColorReset, component, message)
	}
	os.Stdout.Sync()
}

// LogSuccess 成功日志
func LogSuccess(component, message string) {
	log.Printf("%s[SUCCESS]%s [%s] %s\n", ColorGreen, ColorReset, component, message)
	os.Stdout.Sync()
}

// LogWarning 警告日志
func LogWarning(component, message string) {
	log.Printf("%s[WARNING]%s [%s] %s\n", ColorYellow, ColorReset, component, message)
	os.Stdout.Sync()
}

// FormatAddress 格式化地址显示
func FormatAddress(address string) string {
	if len(address) > 10 {
		return address[:6] + "..." + address[len(address)-4:]
	}
	return address
}

// GetChainName 根据链ID获取链名称
func GetChainName(chainID int) string {
	names := map[int]string{
		1: "Ethereum",
		2: "ChainMaker",
		3: "Bubi",
		4: "HaiHe",
		5: "Fabric",
		6: "FISCO-BCOS",
	}

	if name, ok := names[chainID]; ok {
		return name
	}
	return fmt.Sprintf("Chain-%d", chainID)
}
