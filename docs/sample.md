# MoWen 莫问 · 示例与说明

> 调得通，才算写完。

MoWen 是一个本地优先的桌面 API 客户端：请求、断言、集合、环境和 AI 都在你自己的机器上，
数据是能直接 `git diff` 的 JSON。

## 示例集合

第一次打开时，MoWen 会在工作区里放一个叫「示例」的集合：

```
示例/
├── 健康检查.json        GET  https://httpbin.org/get
└── 用户/
    ├── 用户列表.json     GET  {{baseUrl}}/users
    └── 新建用户.json     POST {{baseUrl}}/users
```

配套还有一个叫 `demo` 的环境，变量 `baseUrl = https://jsonplaceholder.typicode.com`。

| 请求 | 断言 |
| --- | --- |
| 健康检查 | 状态码 200、`$.url` 等于 `https://httpbin.org/get?source=mowen`、耗时小于 5000 ms |
| 用户列表 | 状态码 200、`$[0].id` 存在、响应体包含 `Leanne` |
| 新建用户 | 状态码 201、`$.id` 存在 |

「新建用户」还演示了内置变量：`{{$randomString}}`、`{{$randomEmail}}`、`{{$randomPhone}}`，
每次发送都不一样。

### 跑一遍

1. 顶部选环境 `demo`。
2. 左侧点「用户列表」，按 `⌘↵` 发送。
3. 右侧看响应、断言结果；`⌘⇧R` 跑整个集合，报告可以导出成 Markdown。

## 快捷键

| 快捷键 | 做什么 |
| --- | --- |
| `⌘↵` | 发送当前请求 |
| `⌘S` | 保存当前请求 |
| `⌘K` | 快速跳转：搜请求、切集合、跑集合 |
| `⌘N` | 新建请求 |
| `⌘⇧R` | 运行整个集合 |
| `⌘,` | 设置 |

## 变量

四层，从低到高：全局 → 集合 → 环境 → 运行时。

- `{{name}}` 取变量。
- `{{$uuid}}`、`{{$timestamp}}`、`{{$timestampMs}}`、`{{$iso8601}}`、
  `{{$randomInt}}`、`{{$randomString}}`、`{{$randomEmail}}`、`{{$randomPhone}}` 是内置变量。
- 前置脚本 `setVar("id", "42")` 写运行时变量，后置脚本可以读 `status`、`body`、`json`、`headers`。

## 断言

声明式断言：状态码、响应时间、JSONPath、包含、正则、响应头；也可以写一段 JavaScript：

```js
return status === 200 && json.data.length > 0;
```

脚本在 goja 沙箱里跑，没有宿主权限。

## AI

AI 可以完全关掉（设置里）。开了之后：

- **生成文档**：把这个请求写成接口文档，预览后保存到请求里，或导出成 Markdown。
- **生成断言建议**：模型给出断言清单，勾选后插入请求。
- **解释错误**：拿失败响应的上下文问模型。
- **生成测试数据**：填出可用的请求体。
- **对话式修改**：用一句话改请求，模型回一段 JSON，预览后应用。

所有 AI 输出都先进预览，确认后才写入。发往模型前，默认脱敏
`Authorization`、`Cookie`、`key`、`token`、`secret`；API Key 只写进系统钥匙串，不进 git。

## 工作区长什么样

```
mowen/
├── mowen.config.json          设置（AI、代理、超时）
├── collections/               集合，每个请求一个 JSON 文件
│   └── 示例/
│       ├── collection.json    顺序
│       └── 健康检查.json
├── environments/
│   ├── demo.json              变量
│   └── demo.secrets.json      密钥（已 gitignore）
├── docs/                      导出的文档
└── .mowen/history.json        历史
```

## 导入与导出

- 导入：cURL、HAR、OpenAPI。
- 导出：集合 JSON、OpenAPI、Markdown；导出时会清掉密钥。
