package mcpserver

import (
	"testing"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestRegisterMCPTools 确认所有工具都能完成注册（含输入/输出 schema 生成），
// 避免某个字段类型不受 SDK 支持而在服务启动时 panic。
func TestRegisterMCPTools(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "pixwharf-test", Version: "test"}, nil)
	NewProvider().RegisterMCPTools(server)
}
