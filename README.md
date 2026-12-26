# MoWen 莫问

> 调得通，才算写完。

本地优先的桌面 API 客户端：搭请求、发请求、写断言、跑集合，
再让模型帮你补文档、提断言、解释错误。

- 单用户、单机，没有账号、没有协作、没有云同步。
- 数据都在你自己的磁盘上，是能 `git diff` 的 JSON。
- 界面是纯 Go 原生 GUI：没有 HTML、没有 JavaScript、没有 WebView。
- AI 可以完全关掉；输出先预览再落盘。

技术栈：Go + [MyGo](https://mygo.egoist.dev) 的原生 UI（`github.com/egoist/mygo/ui`）。

## 跑起来

```bash
go run .                 # 打开窗口
go test ./...            # 全部测试
go run ./cmd/smoke       # 冒烟检查：开窗 3 秒，确认应用活着
```

打包：

```bash
go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16
mygo build -skip-dmg     # 出 .app；DMG 需要 macOS 的 hdiutil
```

## 目录

```
main.go               入口：开工作区，开窗口
internal/ui/          原生界面：主题、状态、窗口、侧栏、请求构建器、响应、各面板
internal/app/         服务层：工作区、请求、环境、HTTP、历史、Runner、AI、导入导出、桌面
internal/model/       磁盘上的数据形状
internal/store/       读写工作区（纯 JSON 文件）
internal/httpclient/  发请求
internal/vars/        {{变量}} 解析与脱敏
internal/assert/      断言
internal/script/      前置/后置脚本（goja 沙箱）
internal/ai/          AI Provider 与 prompt 模板
internal/store/seed/  首次启动时写入的示例集合
```

## 更多

- [示例与说明](docs/sample.md)：示例集合、快捷键、变量、断言、AI 的用法。
- [验收报告](docs/验收报告.md)：这一版做到了什么。
- [品牌资源](outputs/)：图标。

## 快捷键

`⌘↵` 发送 · `⌘S` 保存 · `⌘K` 跳转 · `⌘N` 新建 · `⌘⇧R` 跑集合 · `⌘,` 设置
