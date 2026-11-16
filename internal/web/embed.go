// Package web 只做一件事：把前端构建产物嵌进二进制。
//
// 这个包必须和产物目录同级——go:embed 的路径不能写 ..，所以 dist 只能待在包目录下。
// 本地构建前先 `rsync -a --delete front/dist/ internal/web/dist/`；
// 打镜像时由 Dockerfile 从 node 阶段直接 COPY 过来。
package web

import "embed"

//go:embed dist
var FS embed.FS
