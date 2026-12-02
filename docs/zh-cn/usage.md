# 使用手册

本手册全面介绍 华为云CLI 的使用方法，涵盖从基础命令语法到各类高级特性的完整内容：

- **基础使用**：命令结构、查找命令和参数、交互式模式、自动补全
- **请求与响应**：端点与自定义接入地址、格式化输出和筛选、资源状态轮询、Dry-run 验证
- **高级特性**：批量操作、JSON 文件输入
- **工具管理**：系统命令

---

## 云服务命令

### 命令结构

华为云CLI 通过内置元数据（metadata）解析云服务开放的 API 规范，自动生成命令行接口。每条命令对应一个华为云 API 操作。

命令遵循统一的结构：

```bash
hcloud <服务简称> <操作名称> [--参数名=参数值 ...]
```

**示例：**

```
hcloud ECS ListCloudServers --cli-region=cn-north-4 --limit=10
│      │   │                │                       └─ 操作参数（API 特有）
│      │   │                └─ 全局参数（--cli- 前缀）
│      │   └─ 操作（云服务开放的 API 的操作标识）
│      └─ 服务简称（如 ECS、VPC）
└─ CLI 工具
```

命令由四个核心部分组成：

1. **CLI 工具名**：固定为 `hcloud`，是命令行入口。
2. **服务简称**：华为云服务的缩写标识，如 `ECS`（弹性云服务器）、`VPC`（虚拟私有云）等。服务名不区分大小写，但推荐使用大写以保持一致性。
3. **操作名称**：云服务开放的 API 的操作标识（operationId），采用 PascalCase（大驼峰）命名风格。
4. **参数列表**：以 `--` 开头的键值对，参数名和值之间用 `=` 连接。

> 服务简称、操作名称、参数列表可通过云服务开放的 API 文档或 CLI 本地帮助（`--help`）查询。

### 参数类型

华为云CLI 的参数分为两类，作用域和使用方式各不相同：

- **全局参数**：用于控制 CLI 工具本身的行为（全部参数通过 `hcloud --help` 获取）：
    - `--cli-profile`：指定使用的认证凭据配置，可在多个凭据间切换
    - `--cli-region`：指定 API 请求的目标区域
    - `--cli-output`：指定响应数据的输出格式（json/table/tsv）
    - `--cli-query`：使用 JMESPath 表达式过滤输出
    - `--cli-waiter`：通过轮询机制等待资源达到目标状态
    - `--cli-endpoint`：自定义 API 请求的接入地址（无需包含协议前缀，华为云CLI 会自动补充`https://`）

- **操作参数**：API 特有的业务参数，不同 API 的参数完全不同。参数名通常与云服务开放的 API 规范中的字段名一致，采用 camelCase（小驼峰）或 kebab-case（短横线）命名（操作参数的具体列表通过 `--help` 查看）。

全局参数与操作参数可混合使用，无顺序要求。CLI 会自动识别参数类型并分别处理。

### 参数值格式

根据参数类型不同，参数值可采用以下格式：

- **字符串**：以普通文本形式传入，如 `--name=my-server`；包含空格和引号等特殊字符时需使用双引号包裹，如 `--name="my server"`。
- **数字**：以数值形式传入，如 `--limit=10`。
- **布尔值**：取值为 `true`（启用）或 `false`（禁用），如 `--enabled=true`。
- **数组**：以 JSON 数组格式传入，使用单引号包裹以避免与内部双引号冲突，如 `--server-ids='["id1","id2"]'`。
- **对象**：以 JSON 对象格式传入，使用单引号包裹，如 `--metadata='{"key":"value"}'`。

---

## 系统命令

系统命令用于管理 CLI 配置和工具功能。与云服务命令不同，系统命令不直接调用华为云 API，而是管理 CLI 工具本身的配置、日志、模板等本地资源。系统命令采用子命令结构，格式为 `hcloud <子命令> <操作> [参数]`。

### 配置管理

配置管理是 CLI 最核心的系统功能，用于管理认证凭据、区域设置等连接信息。CLI 支持多配置（profile）机制，可以同时保存多个配置，在执行命令时通过 `--cli-profile` 切换，适用于管理多个华为云账号或多区域环境的场景。

| 命令 | 说明                                                       |
|------|----------------------------------------------------------|
| `hcloud configure init` | 初始化配置项（交互式）。通过问答方式引导用户输入 AK/SK、Region 等信息，适合首次使用 CLI 时配置 |
| `hcloud configure set` | 设置或修改配置项参数。用于更新已有配置中的特定字段（也可用于初始化，替代 `init`）                 |
| `hcloud configure list` | 列出所有配置项。显示所有已保存的配置名称，便于在多配置环境中切换                         |
| `hcloud configure show` | 查看当前配置项详情。显示当前生效的配置信息，包括认证方式、Region 等                    |
| `hcloud configure delete` | 删除指定配置项。移除不再使用的配置                                        |
| `hcloud configure test` | 验证配置文件格式。尝试加载并解析配置文件，检查格式是否正确                    |
| `hcloud configure clear` | 删除所有配置信息。清除所有已保存的配置，通常在重新初始化或安全审计时使用                     |
| `hcloud configure sso` | SSO 登录配置。配置单点登录（SSO）认证，适用于企业级统一认证场景                      |

配置信息默认保存在 `~/.hcloud/config.json` 文件中。该文件包含敏感信息（如 AK/SK），建议设置适当的文件权限（如 `chmod 600`）以防止未授权访问。

---

## 查找命令和参数

华为云CLI 提供三级帮助系统，帮助信息基于内置元数据（metadata）生成，确保与当前 CLI 版本一致。

```bash
hcloud --help                          # 查看所有可用服务
hcloud ECS --help                      # 查看 ECS 支持的操作及支持 ECS 的区域列表
hcloud ECS ListCloudServers --help     # 查看操作的完整参数列表
```

三个层级分别对应不同的使用场景：

- **服务列表层**（`hcloud --help`）：查看所有可用服务列表。输出包含服务简称和简要描述，适合初次使用 CLI 或不确定服务名称时查阅。
- **操作列表层**（`hcloud <服务> --help`）：查看指定服务支持的所有操作及支持该服务的区域列表，每个操作附带简要说明，适合探索某个服务的能力边界。
- **参数详情层**（`hcloud <服务> <操作> --help`）：查看具体操作的完整参数列表，包含参数名称、类型、是否必填、默认值、取值范围等详细信息。

帮助信息中包含参数类型标识（区分全局参数和操作参数）、必填标识、默认值说明、枚举参数的取值范围以及参数描述。在编写新命令前，建议先查看操作帮助确认参数列表和用法。

---

## 交互式模式

交互式命令行通过 `--interactive` 参数启用，CLI 基于内置元数据提供实时的命令补全提示，逐步引导用户完成操作。该模式无需记忆复杂的 API 参数，适用于不熟悉 API 或探索新服务功能的用户。

### 使用示例

进入交互模式后，CLI 会引导用户逐步补全一条完整的命令。每一步都会以列表形式展示当前可选的内容，并根据已输入的内容实时缩小候选范围：

```bash
hcloud --interactive
使用`Ctrl+C`可切换至新命令行，使用`Ctrl+D`可退出交互模式
> hcloud
         AAD           DDoS高防
         AOM           应用运维管理
         AOS           应用编排服务
         ...（更多服务）

> hcloud ECS
             AcceptScheduleEvent      接受并授权执行计划事件操作
             AddServerGroupMember     添加云服务器组成员
             AssociateServerVirtualIp 云服务器网卡配置虚拟IP地址
             ...（更多操作）

> hcloud ECS ShowServer
                       ShowServer                 查询云服务器详情
                       ShowServerAttachableNicNum 查询虚拟机可挂载网卡
                       ShowServerBlockDevice      查询弹性云服务器单个磁盘信息
                       ...（更多参数）

> hcloud ECS ShowServer 
                        --cli-region (required) [string] 当前可调用的区域。若命令中未输入，将使用当前配置中的cli-region
                        --project_id (required) [string] 若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置中的cli-project-id
                        --server_id  (required) [string] 云服务器ID。

> hcloud ECS ShowServer --server_id=5d0e8822-3f93-4176-a0b0-2d891b66c669 --cli-skip-secure-verify=true
{
  "server": {
    "id": "5d0e8822-3f93-4176-a0b0-2d891b66c669",
    "name": "my-server",
    "status": "ACTIVE",
    ...
  }
}
```

上述示例展示了交互模式的四个阶段：

1. **服务选择**：进入交互模式后，CLI 列出所有全局参数、可用服务及其简要说明
2. **操作选择**：选定服务后，CLI 列出该服务支持的所有操作，并根据输入的前缀自动筛选候选项
3. **参数补全**：选定操作后，CLI 列出该操作的完整参数列表。每个参数标注了以下信息：
    - `(required)`：必填参数标识，未提供时 CLI 会提示错误
    - `[string]`、`[integer]` 等：参数的数据类型标识
    - 参数描述：说明参数的用途和取值要求
4. **命令执行**：所有参数填写完成后按回车执行，CLI 输出 API 响应的 JSON 结果

### 限制说明

- 交互模式每次只能完成一个 API 操作的参数补全和执行。如需连续执行多个操作，需多次进入交互模式或使用非交互模式配合 Shell 脚本。
- 交互提示（包含大量候选列表）会干扰输出流，脚本自动化时建议通过非交互式模式配合 `--cli-query` 精确提取响应数据。

---

## 自动补全

自动补全基于 Shell 的补全协议实现。当用户在命令行中按 Tab 键时，Shell 会通过 `COMP_LINE` 和 `COMP_POINT` 两个环境变量将当前命令行内容和光标位置传递给 CLI，CLI 根据上下文解析后输出候选建议。
默认情况下，这两个变量为空，CLI 会从内置元数据中读取服务列表、操作定义和参数规范，提供实时的补全提示,显著提升命令行操作效率。

> 自动补全不适用于嵌套参数（如 JSON 对象内部字段）

### 开启自动补全

华为云CLI 提供自动补全功能。执行以下命令开启：

```bash
hcloud auto-complete on
```

如需手动测试特定命令行下的补全行为，可以显式设置环境变量触发补全模式：

```bash
# Linux / macOS
COMP_LINE="hcloud ECS List" COMP_POINT=16 hcloud

# PowerShell
$env:COMP_LINE="hcloud ECS List"; $env:COMP_POINT="16"; hcloud
```

上述命令会让 CLI 进入补全模式而非执行 API 调用，直接输出候选结果到标准输出，可用于验证补全逻辑是否符合预期。

### 关闭自动补全

如需关闭自动补全，可以删除 Shell 配置文件中的对应行，或使用以下命令：

```bash
hcloud auto-complete off
```

### 补全类型

自动补全支持以下四种类型的提示：

| 类型 | 示例 | 说明 |
|------|------|------|
| 服务名称 | `ECS`、`VPC` | 所有已注册的华为云服务简称 |
| 操作名称 | `ListCloudServers`、`CreateVpc` | 指定服务支持的所有操作 |
| 参数名称 | `--cli-region`、`--limit` | 全局参数和操作参数 |
| 枚举值 | `ACTIVE`、`SHUTOFF` | 参数的合法取值范围 |

### 使用技巧

- 输入部分字符后按 Tab，如果有多个匹配项，再按一次 Tab 会显示所有候选
- 补全功能依赖内置元数据（metadata），确保 CLI 版本是最新的以获得完整提示

---

## 端点与自定义接入地址

CLI 通常从内置元数据（metadata）中解析 API 的端点，使用户在请求服务 API 时不必关注如何构建请求路径。
如需使用 VPC 内网接入点、访问专属环境或调试自定义服务，可通过 `--cli-endpoint` 参数指定自定义的接入地址以覆盖默认端点。

```bash
hcloud ECS ListCloudServers --cli-region=cn-north-4 --cli-endpoint=ecs.cn-north-4.myhuaweicloud.com
```

> `--cli-endpoint`的参数值无需包含协议前缀（华为云CLI 会自动补充`https://`）此外该参数只影响当前命令的请求地址，不会修改配置文件中的持久化设置。请确保指定的端点能够正常响应目标服务的 API 请求。

---

## 格式化输出和筛选

为满足不同的数据处理需求，华为云CLI 在默认 JSON 输出的基础上，提供两个参数用于输出控制：`--cli-output` 用于切换输出格式，`--cli-query` 用于通过 JMESPath 表达式筛选数据。
这两个参数既可独立使用，也可配合使用，满足程序解析、人工查阅和数据导出等场景的需求。

### 格式化输出

使用 `--cli-output` 指定输出格式，支持 JSON、Table 和 TSV 三种格式：

| 格式 | 适用场景 | 特点 |
|------|---------|------|
| `json`（默认） | 程序解析、脚本处理、保存完整响应 | 保留所有响应字段，支持嵌套结构 |
| `table` | 人工查阅、快速浏览、报告展示 | 自动将数组渲染为表格 |
| `tsv` | 与 Unix 工具配合、数据导入导出 | 制表符分隔，无表头 |

**选择建议：** 程序解析优先选择 JSON（保留完整结构）；人工查阅推荐 Table（直观易读）；需要与其他 Unix 工具组合时使用 TSV（纯文本格式）。

#### JSON

JSON 是 CLI 的默认输出格式，返回完整的 API 响应数据，保留服务端返回的所有字段，包括元数据、分页信息和嵌套结构：

```bash
hcloud ECS ListCloudServers --cli-region=cn-north-4
{
  "servers": [
    {
      "id": "5d0e8822-3f93-4176-a0b0-2d891b66c669",
      "name": "my-server",
      "status": "ACTIVE",
      ...
    }
  ]
}
```

JSON 格式适合程序解析和脚本处理，可直接通过标准 JSON 库读取，或配合 `--cli-query` 参数提取特定字段。

#### Table（表格）

Table 格式将 JSON 响应中的数组字段渲染为易于阅读的表格。该格式会解析 JSON 响应，查找数组类型的字段，并将数组中的每个对象转换为表格行，对象的字段名作为表头。

```bash
hcloud ECS ListCloudServers --cli-region=cn-north-4 --cli-output=table
+---+------------------------------------+----------+------------+--------+--------------+
|No.|             Request_id             |    AZ    |     ID     |  Name  |    Status    |
+---+------------------------------------+----------+------------+--------+--------------+
| 1 |34d9a9b4-94ed-4655-8a49-1e1ba79c2eeb|cn-north-4a|c414f3e1-..|server-01|ACTIVE        |
| 2 |                                    |cn-north-4a|68f894f8-..|server-02|ACTIVE        |
+---+------------------------------------+----------+------------+--------+--------------+
```

由于 Table 格式会展示所有字段，直接输出的表格可能因列数过多而显示不完整。建议配合 `--cli-query` 筛选所需字段：

```bash
hcloud ECS ListCloudServers --cli-region=cn-north-4 \
  --cli-query="servers[*].{ID:id, Name:name, Status:status, AZ:availability_zone}" \
  --cli-output=table
```

表格列名默认使用响应中的字段名，通过在 `--cli-query` 中使用 `{别名:字段名}` 语法可以自定义列名。表格格式适合展示数组类型的数据，嵌套结构会被展平，可能丢失部分信息。

#### TSV（制表符分隔）

TSV（Tab-Separated Values）格式以制表符分隔字段，每行一条记录，不包含表头。与 Table 格式不同，TSV 采用**递归展开**的方式处理嵌套结构：

- 首行返回请求ID
- 每一个对象的信息按照嵌套层级分行展示，用制表符分隔，前缀为键名大写（如 `SERVERS`、`FLAVOR`），便于识别层级关系
- TSV 返回内容无表头，需要配合 `--cli-query` 使用才能准确提取特定字段

```bash
hcloud ECS ListCloudServers --cli-region=cn-north-4 --cli-output=tsv
65b70bca-976c-4011-917c-4fbc4ef28a86
SERVERS cn-north-4a     2026-11-09T09:21:54Z    c414f3e1-0672-4523-9311-971adb2a817d    false   server-01               ACTIVE          0970dd7a1300f5672ff2c003c60ae115        2026-11-09T09:22:36Z      26a146a1e4234169814dc0b74720b937        active
FLAVOR  0       x1.1u.1g        x1.1u.1g        1024    1
SERVERS cn-north-4a     2026-11-09T08:19:57Z    68f894f8-558d-4586-8ccf-a1e803c8cf06    false   server-02               ACTIVE          0970dd7a1300f5672ff2c003c60ae115        2026-11-09T09:22:40Z      26a146a1e4234169814dc0b74720b937        active
FLAVOR  0       x1.1u.1g        x1.1u.1g        1024    1
```

由于 TSV 输出的列顺序取决于响应字段的字母序，且嵌套结构会被展开为多行，**不建议直接使用 `cut` 等工具提取特定字段**。

```bash
# 统计各状态的实例数量（先用 --cli-query 提取 status，再用 jq 转为纯文本）
hcloud ECS ListCloudServers --cli-query="servers[*].status" | jq -r ".[]" | sort | uniq -c

# 导出指定字段到 CSV（先用 --cli-query 选择需要的列）
hcloud ECS ListCloudServers --cli-query="servers[*].{ID:id, Name:name, Status:status}" | jq -r ".[] | [.ID, .Name, .Status] | @csv" > servers.csv
```

### 筛选

JMESPath 是一种 JSON 查询语言，用于从 JSON 数据中提取、筛选和转换数据。
华为云CLI 通过 `--cli-query` 参数支持 JMESPath 查询，在客户端对 API 响应进行筛选和重组。

使用 `--cli-query` 时，CLI 先向华为云 API 发送请求获取完整的 JSON 响应，然后在本地应用 JMESPath 表达式进行筛选和转换，最后输出查询结果。这种方式只输出需要的字段，无需额外的 JSON 解析工具。

```bash
# 提取所有实例名称
hcloud ECS ListCloudServers --cli-query="servers[*].name"
[
  "server-01",
  "server-02"
]
```

`--cli-query` 的输出格式遵循 `--cli-output` 的设置。上述示例未指定 `--cli-output`，因此默认以 JSON 格式输出查询结果。

需要注意的是，`--cli-query` 在客户端执行筛选，会先下载完整响应再过滤。对于数据量较大的查询，建议优先使用 API 提供的服务端过滤参数（如 `--limit`、`--status` 等），以减少网络传输和处理时间。`--cli-query` 更适合在服务端返回结果后进行字段提取和重组。

#### 常用查询模式

```bash
# 提取字段：获取所有实例的名称和状态
hcloud ECS ListCloudServers \
  --cli-query="servers[*].{name:name, status:status}"

# 条件过滤：只返回 ACTIVE 状态的实例
hcloud ECS ListCloudServers \
  --cli-query="servers[?status=='ACTIVE'].{name:name, id:id}"

# 数组索引：获取第一个实例的 flavor ID
hcloud ECS ListCloudServers --cli-query="servers[0].flavor.id"

# 管道操作：获取第一个运行中实例的名称
hcloud ECS ListCloudServers \
  --cli-query="servers[?status=='ACTIVE'] | [0].name"
```

#### 配合表格输出

`--cli-query` 与 `--cli-output=table` 配合使用，可以先筛选数据再渲染为表格。投影中的 key 作为表格列名：

```bash
hcloud ECS ListCloudServers --cli-query="servers[?status=='ACTIVE'].{ID:id, Name:name, Status:status}" --cli-output=table
+---+------------------------------------+---------+------+
|No.|                 ID                 |  Name   |Status|
+---+------------------------------------+---------+------+
| 1 |c414f3e1-0672-4523-9311-971adb2a817d|server-01|ACTIVE|
+---+------------------------------------+---------+------+
| 2 |68f894f8-558d-4586-8ccf-a1e803c8cf06|server-02|ACTIVE|
+---+------------------------------------+---------+------+
```

---

## 资源状态轮询

创建或修改资源后，通常需要轮询直至资源达到特定状态才能继续后续操作。`--cli-waiter` 参数通过周期性调用同一 API，持续检查响应中的 JMESPath 表达式是否等于目标值。
典型场景包括确认 ECS 实例启动完成、验证磁盘挂载就绪、确保资源删除完毕等。

### 参数说明

| 字段 | 必填 | 说明 | 默认值 |
|------|------|------|--------|
| `expr` | 是 | JMESPath 表达式，用于从响应中提取要检查的字段。表达式必须返回单个值（字符串、数字等），不能返回数组或对象 | - |
| `to` | 是 | 期望的目标值，与表达式结果按文本比较 | - |
| `timeout` | 否 | 最大等待时间（秒） | 180 |
| `interval` | 否 | 轮询间隔（秒） | 5 |

### 基本语法

```bash
hcloud <服务> <操作> --cli-waiter='{"expr":"<JMESPath表达式>","to":"<期望值>","timeout":<秒数>,"interval":<秒数>}'
```

### 使用示例

轮询直至 ECS 实例进入运行状态：

```bash
hcloud ECS ShowServer --server_id=5d0e8822-3f93-4176-a0b0-2d891b66c669 --cli-waiter='{"expr":"server.status", "to":"ACTIVE", "timeout":20, "interval":5}'
```

### 注意事项

- `--cli-waiter` 作用于原始 API 响应，`--cli-query` 仅在轮询完成后对最终输出进行过滤
- API 调用或 JMESPath 求值失败时，CLI 将终止轮询操作
- 轮询可能产生大量 API 请求，处理耗时较长的操作时应合理设置 `interval` 和 `timeout`
- `--cli-waiter` 不能与 `--dryrun` 同时使用

---

## Dry-run 验证

对于创建、修改、删除等写操作，建议在执行前进行验证。华为云CLI 提供 `--dryrun` 参数，用于在不发送实际 API 请求的前提下验证命令的正确性。

### 工作原理

Dry-run 模式下，CLI 依次执行以下操作：

1. **参数解析**：解析命令行输入的所有参数
2. **必填校验**：检查所有必填参数是否已提供
3. **格式验证**：验证参数值的格式是否符合要求（如枚举值、正则表达式、数值范围等）
4. **请求构建**：构建完整的 HTTP 请求，包括方法、URI、请求头、请求体
5. **请求预览**：将构建好的请求以 JSON 格式输出，但不发送

Dry-run 输出包含四个关键部分：**method**（HTTP 方法）、**uri**（API 请求路径，包含路径参数）、**headers**（请求头，包含 Content-Type、Authorization 等认证信息）、**body**（请求体内容，包含所有业务参数）。通过预览请求内容，可确认参数是否正确映射到 API 请求。

> `--dryrun` 模式下 `--cli-waiter` 不生效（CLI 不会执行轮询），建议两者不要同时使用

### 使用示例

```bash
hcloud ECS ShowServer --server_id=5d0e8822-3f93-4176-a0b0-2d891b66c669 --dryrun
--------------------------------- dry-run模式跳过实际运行,当前请求为: ---------------------------------
GET https://ecs.cn-north-4.myhuaweicloud.com/v1/e8002fdf089f41479f438c023b4dd122/cloudservers/5d0e8822-3f93-4176-a0b0-2d891b66c669                                                                                                                                                                                  
Content-Type: application/json
X-Project-Id: e8002fdf089f41479f438c023b4dd122
X-Sdk-Date: 20261110T090116Z
Authorization: ****
```

### 验证范围与限制

`--dryrun` 可在本地验证以下内容：必填参数是否遗漏、参数类型是否正确、枚举值是否合法、格式是否符合正则表达式、数值是否在允许范围内。

`--dryrun` 仅能进行本地验证，无法检查以下内容：

- **服务端业务逻辑**：如资源配额限制、依赖关系检查
- **权限验证**：用户是否具有执行该操作的权限
- **资源存在性**：引用的资源 ID 是否真实存在
- **动态参数**：依赖其他 API 返回值的参数

**建议**：对于写操作，先使用 `--dryrun` 验证命令格式，确认无误后再执行。需要注意的是，Dry-run 验证仅覆盖本地可检查的内容，无法替代权限审查和资源影响评估。即使 Dry-run 通过，仍需确认用户具有执行该操作的权限，且操作不会对现有资源造成意外影响。

---

## 批量操作

华为云CLI 本身不提供批量操作命令，但可以通过 Shell 脚本结合 CLI 实现批量处理。常见的批量操作包括批量启动、停止、删除资源和批量查询状态。

### 批量重启服务器

最基础的批量操作是将单条 CLI 命令嵌入循环结构中。该示例展示了如何将一条 ECS 重启命令与 `for` 循环结合，对预定义的服务器 ID 列表依次执行相同操作：

```bash
#!/bin/bash

# 定义要重新启动的服务器 ID 列表
SERVER_IDS=("id1" "id2" "id3")

for id in "${SERVER_IDS[@]}"; do
  echo "Rebooting server: $id"
  hcloud ECS NovaRebootServer --cli-region=cn-north-4 \
    --server_id="$id" --reboot.type="HARD"
done
```

### 批量查询服务器状态

当需要在同一循环中调用多个关联命令时，可以将查询结果作为后续操作的输入。该示例首先通过 `ListCloudServers` 获取所有实例 ID，然后在循环中对每个 ID 调用 `ShowServer` 获取详细信息，展示了多命令串联的协作模式：

```bash
#!/bin/bash

# 获取所有服务器 ID，逐个查询状态
for id in $(hcloud ECS ListCloudServers --cli-region=cn-north-4 \
  --cli-query="servers[*].id" --cli-output=tsv); do
  status=$(hcloud ECS ShowServer --cli-region=cn-north-4 \
    --server_id="$id" --cli-query="server.status")
  echo "Server $id status: $status"
done
```

### 批量删除特定条件的服务器

在实际操作中，通常需要基于特定条件筛选目标资源后再执行操作。该示例展示了如何在 CLI 命令中嵌入 JMESPath 表达式进行条件过滤，并将筛选结果传递给后续的处理逻辑。需要注意的是，批量删除属于高危操作，建议在正式执行前先使用 `--dryrun` 预览将要删除的资源列表：

```bash
#!/bin/bash

read -p "确认删除所有测试服务器? (y/n): " confirm
if [[ "$confirm" == "y" ]]; then
  ids=$(hcloud ECS ListCloudServers --cli-region=cn-north-4 --limit=100 \
    --cli-query="servers[?starts_with(name, 'test-')].id" \
    --cli-output=tsv)
  if [[ "$ids" == *"No data to print"* ]]; then
    echo "没有名称以 test- 开头的服务器。"
    exit 0
  fi
  for id in $ids; do
    echo "Deleting server: $id"
    hcloud ECS DeleteServers --cli-region=cn-north-4 \
      --servers.1.id="$id"
  done
fi
```

### 从文件读取参数

除了硬编码资源 ID 外，还可以将待操作的资源列表存储在外部文件中。这种方式实现了脚本逻辑与操作数据的解耦，便于复用同一脚本处理不同的资源集合。该示例展示了如何逐行读取文件内容，并将其中的每一行作为参数传递给 CLI 命令：

```bash
# servers.txt 每行一个服务器 ID
while read -r id; do
  hcloud ECS ShowServer --cli-region=cn-north-4 \
    --server_id="$id" \
    --cli-query="server.{ID:id, Name:name, Status:status}" \
    --cli-output=table
done < servers.txt
```

### 错误处理

在生产环境中，批量操作需要具备失败容错机制。该示例展示了如何通过捕获命令的退出状态码来记录失败项，并在所有操作完成后汇总报告成功与失败的数量，确保单次失败不会中断整个批次的执行：

```bash
#!/bin/bash

SERVER_IDS=("id1" "id2" "id3")
failed=()

for id in "${SERVER_IDS[@]}"; do
  if hcloud ECS NovaStopServer --cli-region=cn-north-4 --server_id="$id" --os-stop='{}'; then
    echo "Successfully stopped server: $id"
  else
    echo "Failed to stop server: $id"
    failed+="$id "
  fi
done

if [ ${#failed[@]} -gt 0 ]; then
  echo "Failed to stop servers: ${failed[@]}"
  exit 1
fi
```

---

## JSON 文件输入

对于参数结构复杂或参数数量较多的场景，可以将参数保存为 JSON 文件，通过 `--cli-jsonInput` 全局参数将文件内容作为请求体传入 API。

```bash
hcloud <服务> <操作> --cli-region=<区域> --cli-jsonInput=<文件路径>
```

CLI 读取指定的 JSON 文件，将其中的字段映射到 API 的请求参数。
相比在命令行中直接拼接参数，JSON 文件方式具有以下优势：

- 嵌套结构层次分明，易于理解和维护
- 数组、多层嵌套对象等复杂参数可以更直观地表达
- 配置文件可保存、复制和版本控制，便于复用
- 可直接使用 `jq` 等工具验证 JSON 格式，简化调试流程

> 文件路径可以是相对路径或绝对路径，文件扩展名必须为 `.json`。

### 使用示例

创建 ECS 实例时需要传入多个嵌套参数，此时可将这些参数保存到 JSON 文件中：

**server-config.json：**

```json
{
  "server": {
    "name": "my-server",
    "imageRef": "image-id",
    "flavorRef": "s6.large.2",
    "networks": [
      {
        "uuid": "subnet-id"
      }
    ],
    "security_groups": [
      {
        "name": "default"
      }
    ],
    "metadata": {
      "owner": "admin",
      "env": "production"
    }
  }
}
```

**执行命令：**

```bash
hcloud ECS CreateServer --cli-region=cn-north-4 --cli-jsonInput=server-config.json
```

### 生成参数模板

对于不熟悉的 API，可以使用 `--skeleton` 生成参数模板（骨架文件），CLI 会输出包含所有参数占位符和使用说明的 JSON 文件（命名为{ServiceName}_{OperationId}_{language}-{timestamp}.json）：

```bash
hcloud ECS NovaCreateServers --skeleton
```

生成的模板文件包含参数的类型描述和填写指引，编辑后使用：

```bash
hcloud ECS NovaCreateServers --cli-region=cn-north-4 --cli-jsonInput=ECS_NovaCreateServers_cn-{date}.json
```

### 注意事项

- JSON 文件必须是合法的 JSON 格式，可以使用 `jq . config.json` 验证
- 文件编码必须是 UTF-8，不能包含 BOM
- 文件大小不能超过 5MB
- `--cli-jsonInput` 是全局参数，适用于所有有请求体的 API 操作，且可与命令行中的其他操作参数混用
