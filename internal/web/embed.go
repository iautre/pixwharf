package web

import "embed"

// FS 内嵌前端构建产物（front/dist → web/dist）
// Docker 构建时由 Dockerfile 将 front/dist 复制到 web/dist
//
//go:embed dist
var FS embed.FS
