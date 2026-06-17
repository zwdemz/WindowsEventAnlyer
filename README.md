# Windows Event Analyzer

Windows Event Analyzer 是一款基于 **Wails + Go + Vue 3** 的 Windows 事件日志桌面分析工具，用于离线导入、解析、筛选和分析 `.evtx` 日志文件，支持安全登录审计、进程创建分析、规则命中标记、进程树展示、摘要生成与 Excel 导出。

当前版本已改造为 **纯 Wails 桌面应用**：前端静态资源嵌入 Go 二进制，前后端通过 Wails 绑定通信，不再依赖本地 HTTP 端口。

## 功能特性

- **桌面端单程序运行**：通过 Wails 打包为 Windows `.exe`，无需启动独立后端服务。
- **EVTX 文件导入**：通过系统文件选择框选择 `.evtx` 文件，导入后自动复制到运行目录并解析。
- **事件列表查询**：支持事件 ID、关键字、严重等级、分页等条件筛选。
- **结构化内容展示**：离线解析时自动将 `EventData` 字段渲染为可读消息细节，并为常见事件 ID 增加中文标题。
- **内置安全规则**：内置登录审计、进程创建、PowerShell、可疑命令、日志清除等规则。
- **自定义规则管理**：支持新增、编辑、删除、重新加载自定义规则。
- **进程树分析**：基于进程创建事件构建父子进程关系树。
- **报告摘要生成**：根据解析结果生成文本摘要。
- **Excel 导出**：支持导出 `.xlsx` 报告，并通过系统保存对话框选择保存路径。
- **自包含资源释放**：首次运行时自动释放 `config.yaml`、`rules/`、`uploads/`、`logs/` 等运行资源到 exe 所在目录。

## 技术栈

| 模块 | 技术 |
|---|---|
| 桌面框架 | Wails v2.12.0 |
| 后端 | Go 1.22 |
| 前端 | Vue 3 + Vite + Vue Router + Element Plus + Pinia |
| 配置 | Viper + YAML |
| 日志 | Zap |
| EVTX 解析 | `github.com/0xrawsec/golang-evtx` |
| Excel 导出 | `github.com/xuri/excelize/v2` |
| 打包产物 | Windows GUI `.exe` |

## 工程结构

```text
WindowsEventAnlyer/
├── README.md
├── .gitignore
├── backend/                         # Wails 主工程
│   ├── app.go                       # Wails App 绑定：文件选择、另存为
│   ├── main.go                      # Wails 启动入口、依赖装配、资源释放
│   ├── wails.json                   # Wails 构建配置
│   ├── config.yaml                  # 默认运行配置
│   ├── go.mod / go.sum              # Go 依赖
│   ├── build/                       # Wails 图标、Windows manifest、安装器模板
│   ├── frontend/                    # Vue 3 前端
│   │   ├── package.json
│   │   ├── vite.config.js
│   │   ├── src/
│   │   │   ├── api/                 # Wails 绑定调用封装
│   │   │   ├── router/              # 页面路由
│   │   │   ├── styles/              # 全局样式
│   │   │   ├── utils/               # Wails 调用错误处理
│   │   │   └── views/               # Home/EventList/ProcessTree/RuleManager/Report
│   │   └── wailsjs/                 # Wails 自动生成绑定文件
│   ├── internal/
│   │   ├── config/                  # 配置加载与路径解析
│   │   ├── controller/              # Wails 绑定控制层
│   │   ├── dao/                     # EVTX 文件与规则文件访问
│   │   ├── dto/                     # 请求/响应结构
│   │   ├── model/                   # 事件、规则、进程树、报告模型
│   │   └── service/                 # 解析、分析、筛选、进程树、摘要、导出服务
│   ├── pkg/logger/                  # 日志工具
│   └── rules/
│       ├── builtin/                 # 内置规则
│       └── custom/                  # 自定义规则目录
└── docs/
    └── superpowers/specs/           # 设计文档
```

## 页面说明

| 页面 | 功能 |
|---|---|
| 首页 | 选择并解析 `.evtx` 文件、文件列表、统计卡片 |
| 事件列表 | 事件 ID、时间、级别、来源、消息、严重等级展示与筛选 |
| 进程树 | 根据进程创建事件构建进程父子关系 |
| 规则管理 | 查看内置规则、维护自定义规则、重新加载规则 |
| 分析报告 | 生成文本摘要、导出 Excel 报告 |

## 重点事件 ID 覆盖

内置消息标题覆盖常见运维与安全排查场景：

| 排查场景 | 事件 ID |
|---|---|
| 开机慢 / 启动异常 | 100、101、219、7000、6005 |
| 蓝屏 / 意外关机 | 41、6008、1001 |
| 服务启动失败 | 7000、7001、7023、7024 |
| 登录异常 / 暴力破解 | 4624、4625、4672 |
| 账户权限变更 | 4720、4722、4732、4719 |
| 软件崩溃 / 应用异常 | 1000、1001、1026 |
| 系统更新失败 | 10001、8001 |
| 进程 / 任务 / 服务 | 4688、4689、4697、4698、4699、4702、7045 |

> 说明：Windows 事件查看器中的完整自然语言消息依赖源机器的消息资源 DLL。离线解析 `.evtx` 时无法可靠加载这些资源，因此本项目使用“事件中文标题 + EventData 结构化字段”的方式展示细节。

## 环境要求

| 工具 | 版本建议 | 说明 |
|---|---|---|
| Windows | Windows 10+ | 桌面端运行环境 |
| WebView2 Runtime | 系统已安装或由 Wails 安装器处理 | Wails 桌面窗口依赖 |
| Go | 1.22+ | 后端构建 |
| Node.js | 18+ | 前端依赖安装与构建 |
| Wails CLI | 2.12.0 | 桌面端开发与打包 |

安装 Wails CLI：

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
```

检查工具链：

```powershell
wails version
go version
node --version
npm --version
```

## 本地开发

进入主工程目录：

```powershell
cd backend
```

安装前端依赖：

```powershell
cd frontend
npm install
cd ..
```

生成 Wails 绑定：

```powershell
wails generate module
```

启动开发模式：

```powershell
wails dev
```

开发模式会启动 Wails 窗口，并使用 Vite 前端热更新。

## 构建 exe

```powershell
cd backend
wails build
```

构建完成后生成：

```text
backend/build/bin/windows-event-analyzer.exe
```

双击该文件即可运行。首次运行会在 exe 所在目录自动生成：

```text
config.yaml
rules/
uploads/
logs/
exports/
data/
```

## 命令参考

<!-- AUTO-GENERATED:COMMANDS -->
| 命令 | 执行目录 | 说明 |
|---|---|---|
| `npm run dev` | `backend/frontend` | 启动 Vite 前端开发服务器 |
| `npm run build` | `backend/frontend` | 构建 Vue 前端静态资源 |
| `npm run preview` | `backend/frontend` | 预览已构建的前端资源 |
| `wails generate module` | `backend` | 根据 Go 绑定生成 `frontend/wailsjs/` |
| `wails dev` | `backend` | 启动 Wails 桌面开发模式 |
| `wails build` | `backend` | 构建 Windows 桌面 exe |
| `go build ./...` | `backend` | 编译校验 Go 代码 |
| `go mod tidy` | `backend` | 整理 Go 依赖 |
<!-- /AUTO-GENERATED:COMMANDS -->

## 配置说明

默认配置文件：`backend/config.yaml`

<!-- AUTO-GENERATED:CONFIG -->
| 配置项 | 默认值 | 说明 |
|---|---|---|
| `server.uploadDir` | `./uploads` | EVTX 文件导入目录；运行时解析为 exe 所在目录下的绝对路径 |
| `server.maxFileSize` | `104857600` | 最大导入文件大小，默认 100MB |
| `log.level` | `info` | 日志级别 |
| `log.logDir` | `./logs` | 日志输出目录；运行时解析为 exe 所在目录下的绝对路径 |
| `storage.dataDir` | `./data` | 数据目录 |
| `storage.exportDir` | `./exports` | Excel 报告导出目录 |
| `rules.builtinDir` | `./rules/builtin` | 内置规则目录 |
| `rules.customDir` | `./rules/custom` | 自定义规则目录 |
| `rules.autoReload` | `true` | 是否启用规则自动重载预留配置 |
<!-- /AUTO-GENERATED:CONFIG -->

## 规则格式

规则文件位于：

```text
backend/rules/builtin/*.yaml
backend/rules/custom/*.yaml
```

规则示例：

```yaml
rules:
  - id: login_failure
    name: 登录失败
    description: 检测 Windows 登录失败事件
    event_ids: [4625]
    conditions: []
    severity: medium
    tags: [login, security]
    enabled: true
```

字段说明：

| 字段 | 说明 |
|---|---|
| `id` | 规则唯一标识 |
| `name` | 规则名称 |
| `description` | 规则描述 |
| `event_ids` | 匹配的 Windows 事件 ID 列表 |
| `conditions` | 字段条件，支持 `equals`、`contains`、`regex` |
| `severity` | 严重等级：`low`、`medium`、`high`、`critical` |
| `tags` | 标签列表 |
| `enabled` | 是否启用 |

## 运行数据与版本控制

以下内容为运行产物或敏感/大文件，不应提交到 Git：

- `backend/frontend/node_modules/`
- `backend/frontend/dist/`
- `backend/build/bin/`
- `backend/uploads/`
- `backend/logs/`
- `backend/exports/`
- `*.evtx`
- `*.exe`
- `*.xlsx`

已通过根目录 `.gitignore` 忽略。

## 常见问题

### 1. 双击 exe 没反应

确认 WebView2 Runtime 是否安装。如果缺失，可安装 Microsoft Edge WebView2 Runtime。

### 2. 提示找不到 config.yaml

当前版本已自动释放内嵌 `config.yaml` 到 exe 所在目录。若仍出现该问题，请确认 exe 所在目录是否可写。

### 3. 事件消息不是 Windows 事件查看器原文

这是离线 EVTX 解析限制。事件查看器原文依赖系统消息资源 DLL，本项目使用中文事件标题和 EventData 结构化字段展示细节。

### 4. Git push 提示 `src refspec main does not match any`

请确认项目根目录是：

```powershell
cd E:\github\WindowsEventAnlyer
git branch --show-current
git log --oneline -1
```

不要在 `backend` 下重新执行 `git init` 生成嵌套仓库。

## 作者

- Author：zwdemz
- Email：73386299+zwdemz@users.noreply.github.com

## License

未声明。使用或分发前请根据实际需求补充许可证文件。
