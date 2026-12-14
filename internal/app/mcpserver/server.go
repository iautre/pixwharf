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
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_search_files",
		Description: "分页搜索文件，支持文件名模糊搜索与标签筛选",
	}, s.searchFiles)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_get_file_url",
		Description: "按 key 获取文件外链与缩略图地址",
	}, s.getFileURL)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_read_file",
		Description: "按 key 读取文件内容：图片返回图像，文本返回正文，其余返回 base64",
	}, s.readFile)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_upload_file",
		Description: "上传文件：传入文件名与 base64 内容，存入当前用户的默认应用与绑定驱动",
	}, s.uploadFile)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_update_file",
		Description: "更新文件的备注与标签",
	}, s.updateFile)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_delete_file",
		Description: "按 key 删除文件",
	}, s.deleteFile)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pixwharf_recognize_file",
		Description: "用 AI 为图片生成标签与备注（需配置 AI_API_KEY）",
	}, s.recognizeFile)
}
