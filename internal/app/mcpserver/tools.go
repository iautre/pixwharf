package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/iautre/pixwharf/internal/app/service"
	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// jsonOut 是各 tool 的统一输出：把 service 返回值序列化成 JSON 放入 data。
type jsonOut struct {
	Data json.RawMessage `json:"data" jsonschema:"接口返回 JSON"`
}

func wrap(v any) (jsonOut, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return jsonOut{}, fmt.Errorf("序列化失败: %w", err)
	}
	return jsonOut{Data: b}, nil
}

func (s *Server) listApps(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, jsonOut, error) {
	var svc service.AppService
	res, err := svc.List(ctx)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}

func (s *Server) listDrivers(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, jsonOut, error) {
	var svc service.DriverService
	res, err := svc.List(ctx)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}

func (s *Server) listFiles(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, jsonOut, error) {
	var svc service.FileService
	res, err := svc.List(ctx)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}

type fileInfoIn struct {
	Key string `json:"key" jsonschema:"文件 key"`
}

func (s *Server) fileInfo(ctx context.Context, _ *mcp.CallToolRequest, in fileInfoIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Key == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少 key")
	}
	var svc service.FileService
	res, err := svc.GetInfo(ctx, in.Key)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}
