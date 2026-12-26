# MoWen 莫问

> 调得通，才算写完。

本地优先的桌面 API 客户端：搭请求、发请求、写断言、跑集合，
再让模型帮你补文档、提断言、解释错误。

- 单用户、单机，没有账号、没有协作、没有云同步。
- 数据都在你自己的磁盘上，是能 `git diff` 的 JSON。
- 请求由 Go 侧发出，前端不碰网络。
- AI 可以完全关掉；输出先预览再落盘。

技术栈：mygo + React 18 + TypeScript + Vite + Tailwind 4 + Zustand。

## 跑起来

```bash
bun install
bun run generate     # 生成 src/mygo.ts（Go 侧的接口）
bun run dev          # mygo dev：起 Vite 和桌面端
```

其它命令：

```bash
bun run typecheck    # tsc --noEmit
bun run build:web    # 前端产物
bun run build        # mygo build：打桌面应用
go test ./...        # 后端测试
```

## 目录

```
main.go               入口，注册服务，开窗口
internal/app/         前端调用的服务：工作区、请求、环境、HTTP、历史、Runner、AI、导入导出、桌面
internal/model/       磁盘上的数据形状
internal/store/       读写工作区（纯 JSON 文件）
internal/httpclient/  发请求
internal/vars/        {{变量}} 解析与脱敏
internal/assert/      断言
internal/script/      前置/后置脚本（goja 沙箱）
internal/ai/          AI Provider 与 prompt 模板
src/                  React 前端
internal/store/seed/  首次启动时写入的示例集合
```

## 更多

- [示例与说明](docs/sample.md)：示例集合、快捷键、变量、断言、AI 的用法。
- [品牌资源](outputs/)：图标。

## 快捷键

`⌘↵` 发送 · `⌘S` 保存 · `⌘K` 跳转 · `⌘N` 新建 · `⌘⇧R` 跑集合 · `⌘,` 设置
