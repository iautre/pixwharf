package mcpserver

import (
	"github.com/iautre/gowk"
	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewProvider 构建 pixwharf MCP provider。
// tool 直接调用 internal/app/service（与 HTTP handler 同一份逻辑），不走 HTTP 回连；
// 鉴权由挂载时的中间件负责（见 router：与受保护 HTTP 接口同一道 mw.Login + mw.UserAuth，
// 后者会把 *User 写入 context 供 service 做用户隔离）。
func NewProvider() *Server { return &Server{} }

// Server 仅负责把 pixwharf 业务 service 注册为 MCP tool。
type Server struct{}

func (s *Server) MCPName() string    { return "pixwharf" }
func (s *Server) MCPVersion() string { return gowk.Version }

func (s *Server) RegisterMCPTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_list_apps",
		Description: "获取当前用户的应用列表",
	}, s.listApps)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_list_drivers",
		Description: "获取当前用户的存储驱动列表",
	}, s.listDrivers)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_list_files",
		Description: "获取文件列表",
	}, s.listFiles)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_get_file_info",
		Description: "按 key 获取单个文件信息",
	}, s.fileInfo)
}
