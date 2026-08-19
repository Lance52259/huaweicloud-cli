# HWCloudCLI

**华为云命令行管理工具**

基于华为云 OpenAPI 打造，命令与 API 一一对应，灵活性高且易于扩展

[简体中文](README-CN.md) · [English](README-EN.md) · [G42 Cloud](README-G42.md) · [移动云](README-ECLOUD.md) · [CaeCLI](README-CAE.md) · [FE CLI](README-FE.md) · [Cloud CLI](README-CLOUD.md) · [PCloud CLI](README-PCLOUD.md)

![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square)
![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20Windows%20%7C%20macOS-blue?style=flat-square)
![Architecture](https://img.shields.io/badge/arch-x86__64%20%7C%20ARM64-orange?style=flat-square)
![License](https://img.shields.io/badge/license-Apache%202.0-green?style=flat-square)

---

>  KooCLI 使用 OpenAPI 方式访问云产品，确保您已经开通了要使用的云产品。您可以在 [华为云 API Explorer](https://apiexplorer.developer.huaweicloud.com/) 查看产品 API 文档。

---

## ✨ 特性<a id="te-se"></a>

> 📦 **单一可执行文件** — 绿色免安装，解压即用
>
> 🖥️ **跨平台** — 支持 Linux / Windows / macOS（x86_64 / ARM64）
>
> 🔗 **API 一一对应** — 命令与华为云 API 直接映射，灵活性高
>
> 🔐 **多认证模式** — AKSK / 临时AKSK / 委托 / ECS委托 / SSO / AssumeRole / Token
>
> 💬 **交互式模式** — 逐步引导构建命令，支持 Tab 自动补全
>
> 🔍 **JMESPath 查询** — 灵活筛选和转换输出结果
>
> 📊 **多格式输出** — JSON / Table / TSV
>
> ⏳ **结果轮询** — Waiter 机制支持异步 API 等待
>
> 📡 **离线模式** — 下载元数据包，无网络环境可使用
>
> 🔒 **国密支持** — SM4 加密，满足合规要求

---

## 📑 目录<a id="mu-lu"></a>

| | | |
|:---|:---|:---|
| [安装](#an-zhuang) | [快速配置](#kuai-su-pei-zhi) | [基本使用](#ji-ben-shi-yong) |
| [认证模式](#ren-zheng-mo-shi) | [配置管理](#pei-zhi-guan-li) | [输出与查询](#shu-chu-yu-cha-xun) |
| [高级功能](#gao-ji-gong-neng) | [CCE集群管理](#cce-ji-qun-guan-li) | [常见问题](#chang-jian-wen-ti) |
| [系统命令](#xi-tong-ming-ling) | | |

---

## 📥 安装<a id="an-zhuang"></a>

**Linux / macOS（一键安装，推荐）：**

```bash
curl -sSL https://cn-north-4-hdn-koocli.obs.cn-north-4.myhuaweicloud.com/cli/latest/hcloud_install.sh -o ./hcloud_install.sh && bash ./hcloud_install.sh -y
```

> 安装脚本自动检测系统架构（x86_64 / aarch64），默认安装到 `/usr/local/hcloud/`，并创建符号链接。支持 SHA256 校验。

**Windows：**

```powershell
# PowerShell 管理员模式
irm https://cn-north-4-hdn-koocli.obs.cn-north-4.myhuaweicloud.com/cli/latest/hcloud_install.ps1 -o ./hcloud_install.ps1; ./hcloud_install.ps1
```

**手动下载：**

前往官方文档页面获取各平台安装包：

| 平台 | 架构 | 下载地址 |
|:-----|:-----|:---------|
| Linux | x86_64 / ARM64 | [华为云 CLI 下载页面](https://support.huaweicloud.com/qs-hcli/hcli_02_003.html) |
| macOS | x86_64 / ARM64 | [华为云 CLI 下载页面](https://support.huaweicloud.com/qs-hcli/hcli_02_003.html) |
| Windows | x86_64 / ARM64 | [华为云 CLI 下载页面](https://support.huaweicloud.com/qs-hcli/hcli_02_003.html) |

> **推荐使用一键安装脚本**，自动检测系统架构并完成配置。

**验证：**

```bash
hcloud version
```

---

## ⚡ 快速配置<a id="kuai-su-pei-zhi"></a>

首次使用 KooCLI 时，需要通过交互式命令配置凭据信息。配置完成后，凭据将加密存储在本地配置文件中。

```bash
hcloud configure init
```

交互式配置过程：

```
开始初始化配置,其中"Secret Access Key"输入内容匿名化处理,获取参数可参考'https://support.huaweicloud.com/usermanual-hcli/hcli_09_001.html'
Access Key ID [required]: ********
Secret Access Key [required]: ****
Secret Access Key (again): ****
Region: cn-north-1
```

**配置文件位置：**

| Linux | macOS | Windows |
|:------|:------|:--------|
| `~/.hcloud/config.json` | `~/.hcloud/config.json` | `%USERPROFILE%\.hcloud\config.json` |

---

## 📖 基本使用<a id="ji-ben-shi-yong"></a>

### 命令语法结构

KooCLI 命令遵循以下结构：

```
hcloud <产品> <操作> [全局参数] [操作参数]
```

**示例：**

```
hcloud ECS NovaListServers --cli-profile=default --cli-region=cn-north-1 --limit=10
│      │   │               │                     │                       │
│      │   │               │                     │                       └─操作参数（API 特有参数，通过 --help 查看）
│      │   │               │                     └─全局参数（如 --cli-region, --cli-profile）
│      │   └─ 操作（API 名称，通过 --help 查看）
│      └─ 产品名称（如 ECS, VPC 等）
└─ CLI 命令（Windows 下为 `hcloud.exe`，Linux/Mac 下为 `hcloud`）
```

> **说明**：
> - `NovaListServers` 是操作（API 名称），通过 `hcloud ECS --help` 列出某服务可用 API
> - `--cli-profile=default` 和 `--cli-region=cn-north-1` 是**全局参数**（所有命令通用）
> - `--limit=10` 是**操作参数**（API 特有参数，不同 API 不同）
> - 全局参数与操作参数无顺序要求，可混合使用

### 交互式模式

```bash
hcloud --interactive
```

逐步提示选择云服务、API 操作和参数，支持 Tab 自动补全。适合不熟悉命令行的用户。

**全局参数分类：**

| 类别 | 参数 | 说明 |
|:-----|:-----|:-----|
| 认证 | `--cli-profile` | 指定配置项名称 |
| | `--cli-access-key` | 访问密钥 ID（AK/SK 模式） |
| | `--cli-secret-key` | 秘密访问密钥（AK/SK 模式） |
| | `--cli-security-token` | 安全令牌（临时凭据） |
| | `--cli-x-auth-token` | 认证 Token（Token 模式） |
| 区域 | `--cli-region` | API 调用区域 |
| | `--cli-project-id` | 项目 ID |
| | `--cli-domain-id` | 账户 ID |
| 输出 | `--cli-output` | 输出格式（json/table/tsv） |
| | `--cli-query` | JMESPath 查询表达式 |
| | `--cli-output-rows` | 表格输出层级深度 |
| | `--cli-output-cols` | 表格输出列 |
| | `--cli-output-num` | 是否打印行号（true/false） |
| 网络 | `--cli-endpoint` | 自定义服务端点 |
| | `--cli-connect-timeout` | 连接超时时间（秒） |
| | `--cli-read-timeout` | 读取超时时间（秒） |
| 调试 | `--debug` | 开启调试模式 |
| | `--dryrun` | 试运行，不发送实际请求 |
| 其他 | `--cli-jsonInput` | JSON 格式输入参数 |
| | `--cli-lang` | 界面语言（zh-cn/en-us） |

### Dry-run 模式

```bash
hcloud ECS NovaCreateServers --cli-region=cn-north-1 --dryrun  # 校验参数，不实际执行
```

用于在正式执行前验证参数是否正确。

---

## 🔐 认证模式<a id="ren-zheng-mo-shi"></a>

| 模式 | 代码值 | 说明 | 推荐场景 | 凭据传递方式 |
|:-----|:-------|:-----|:---------|:------------|
| **AKSK** | `AKSK` | 访问密钥（AK/SK），HMAC-SHA256 签名 | 日常使用，**推荐** | 配置文件 |
| **临时AKSK** | `DerivedAkSk` | 临时访问密钥，需配合 Security Token | 临时访问场景 | 配置文件 |
| **委托** | `agency` | 通过 IAM 委托获取临时凭据 | 企业身份授权 | 配置文件 |
| **ECS委托** | `ecsAgency` | ECS 实例自动获取临时凭据 | ECS 服务器上运行 | 自动获取，无需传递 |
| **SSO** | `SSO` | 单点登录认证 | 企业统一身份管理 | 配置文件 |
| **AssumeRole** | `AssumeRole` | 角色扮演获取临时凭据 | 跨账号授权访问 | 配置文件 |
| **Token** | `token` | 认证 Token | 特定 API 调用 | 配置文件 |

> **说明**：`configure init` 始终创建 AKSK 模式的 `default` 配置项。其他模式通过 `configure set` 提供对应参数自动推断（如提供 `--cli-access-key` 推断为 AKSK）。

#### 🔑 AKSK 配置详情

```bash
hcloud configure init  # 创建 AKSK 模式的 default 配置项，交互输入 AK/SK/Region
```

获取 AK/SK：[创建访问密钥](https://support.huaweicloud.com/usermanual-hcli/hcli_09.html)

**临时 AK/SK 场景**：使用 AKSK 模式，同时配置 Security Token，均存储在配置文件中。

```bash
hcloud configure set --cli-profile=temp \
    --cli-access-key=xxx --cli-secret-key=xxx --cli-security-token=xxx --cli-region=cn-north-1
```

> 说明：临时 AK/SK 会话令牌有效期较短，请关注过期时间。

#### 🖥️ ECS 委托配置详情

在 ECS 实例上自动获取临时凭据，无需配置 AK/SK：

```bash
hcloud configure set --cli-profile=ecs --cli-region=cn-north-1
hcloud ECS NovaListServers --cli-profile=ecs --cli-region=cn-north-1
```

前提条件：ECS 实例已配置 IAM 委托。详见 [在ECS上通过委托访问其他云服务](https://support.huaweicloud.com/bestpractice-iam/iam_0511.html)。

#### 🔐 SSO 单点登录

```bash
hcloud configure sso
```

按提示输入 SSO Start URL 和 Region，通过浏览器完成身份认证。

#### 🎭 委托 / AssumeRole 配置详情

委托（`agency`）和 AssumeRole 模式参数相同，均需指定委托方信息及源配置项：

```bash
# 1. 确保有源配置项（保存被委托方 AK/SK）
hcloud configure init  # 创建 default 配置项

# 2. 创建委托配置项，指向源配置项
hcloud configure set --cli-profile=cross-account \
    --cli-agency-domain-id=委托方账号ID --cli-agency-name=委托名称 \
    --cli-source-profile=default --cli-region=cn-north-1
```

> `--cli-agency-domain-id` 与 `--cli-agency-domain-name` 二选一，均须与 `--cli-agency-name` 同时使用。

---

## 🛠️ 配置管理<a id="pei-zhi-guan-li"></a>

### 多配置项

`configure init` 创建 `default` 配置项，`configure set` 创建其他配置项：

```bash
hcloud configure init  # 初始化 default 配置项
hcloud configure set --cli-profile=prod --cli-access-key=xxx --cli-secret-key=xxx --cli-region=cn-north-1  # 创建 prod 配置项
hcloud configure list  # 查看所有配置项
hcloud configure show  # 查看当前配置项
hcloud configure delete --cli-profile=prod  # 删除配置项
```

### 配置文件格式

配置文件位于 `~/.hcloud/`，分为两个文件：

| 文件 | 说明 |
|------|------|
| `config.json` | 认证凭据（加密存储），包含 `mode`、`accessKeyId`、`secretAccessKey` 等 |
| `config_ext.json` | 扩展配置（超时、项目ID、委托信息等） |

<details>
<summary>查看配置文件结构示例</summary>

**config.json 结构示例：**

```json
{
   "configVersion": "2",
   "masterKeySource": "keyring",
   "encryptAlgorithm": "AES-256-GCM",
   "language": "cn",
   "offline": "false",
   "current": "default",
   "profiles": [
      {
         "name": "default",
         "mode": "AKSK",
         "accessKeyId": "加密存储的AK",
         "secretAccessKey": "加密存储的SK",
         "securityToken": "",
         "region": "cn-north-1",
         "xAuthToken": "",
         "expiresAt": ""
      }
   ]
}
```

**config_ext.json 结构示例：**

```json
{
   "configVersion": "2",
   "warning": "true",
   "profiles": [
      {
         "name": "default",
         "skipSecureVerify": "false",
         "readTimeout": 10,
         "connectTimeout": 5,
         "retryCount": 0,
         "projectId": "",
         "domainId": ""
      },
      {
         "name": "prod",
         "skipSecureVerify": "false",
         "readTimeout": 10,
         "connectTimeout": 5,
         "retryCount": 0,
         "projectId": "",
         "domainId": "",
         "agencyDomainId": "委托方账号ID",
         "agencyDomainName": "委托方账号名称",
         "agencyName": "委托名称",
         "sourceProfile": "default"
      }
   ]
}
```

> **说明**：`mode` 字段属于 `config.json` 的 profile（认证模式），`agencyDomainId`/`agencyName`/`sourceProfile` 等委托信息属于 `config_ext.json` 的 profile。AssumeRole 模式下，`sourceProfile` 指向 `config.json` 中存有被委托方 AK/SK 的配置项。

</details>

---

## 📊 输出与查询<a id="shu-chu-yu-cha-xun"></a>

### 输出格式

通过 `--cli-output` 指定：

```bash
hcloud ECS NovaListServers --cli-output=json   # JSON（默认）
hcloud ECS NovaListServers --cli-output=table  # 表格
hcloud ECS NovaListServers --cli-output=tsv    # TSV
```

<details>
<summary>📄 输出示例</summary>

**JSON：**
```json
{
   "servers": [
      {"id": "xxx-xxx", "name": "server-01", "status": "ACTIVE"}
   ]
}
```

**Table：**
```
id          name        status
xxx-xxx     server-01   ACTIVE
```

**TSV：**
```
xxx-xxx	server-01	ACTIVE
```

</details>

### JMESPath 查询

使用 `--cli-query` 筛选和转换输出：

```bash
hcloud ECS NovaListServers --cli-query="servers[*].name"                              # 提取名称列表，[*] 提取所有元素的 name
hcloud ECS NovaListServers --cli-query="servers[?status=='ACTIVE'].{name:name, id:id}" # 按状态筛选，? 条件过滤，{} 对象投影
hcloud ECS NovaListServers --cli-query="servers[0].flavor.id"                         # [0] 按索引访问，提取嵌套字段
```

> 📖 JMESPath 语法参考：[jmespath.org](https://jmespath.org/tutorial.html)

---

## 🚀 高级功能<a id="gao-ji-gong-neng"></a>

### 结果轮询（Waiter）

持续轮询异步 API 结果，直到满足条件：

```bash
hcloud ECS NovaCreateServers \
  --cli-waiter='{"expr":"server.status","to":"ACTIVE","timeout":300}' \
  --cli-region=cn-north-1
```

| 参数 | 类型 | 必填 | 说明 |
|:-----|:-----|:-----|:-----|
| `expr` | string | ✅ | JMESPath 表达式，指定被轮询字段 |
| `to` | string | ✅ | 目标值 |
| `timeout` | int | ❌ | 超时时间（秒），1-600，默认 180 |
| `interval` | int | ❌ | 轮询间隔（秒），2-10，默认 5 |

### JSON 文件输入

```bash
hcloud ECS NovaCreateServers --skeleton > params.json     # 生成参数骨架
hcloud ECS NovaCreateServers --cli-jsonInput=params.json  # 使用 JSON 文件调用
```
适用于参数较多或需要复用的场景。

### 离线模式

```bash
hcloud meta download                                              # 下载离线元数据包
hcloud ECS NovaListServers --cli-offline --cli-region=cn-north-1  # 离线使用
```

---

## ☸️ CCE 集群管理<a id="cce-ji-qun-guan-li"></a>

CCE（云容器引擎）集群管理命令，用于操作华为云 CCE 集群资源。

### 基本使用

#### 基础命令

**查看集群列表：**

```bash
hcloud cce list-cluster --region=cn-north-1 --project-id=xxx
```

| 参数 | 说明 |
|:-----|:-----|
| `--region` | 区域（必填） |
| `--project-id` | 项目 ID（必填） |
| `--ak` | 可选，访问密钥 ID（优先使用配置文件凭据） |
| `--sk` | 可选，秘密访问密钥 |
| `--security-token` | 可选，安全令牌（临时凭据） |
| `--cce-endpoint` | 可选，自定义 CCE API 端点 |

#### 进阶命令

**获取集群访问凭证（Token）：**

```bash
hcloud cce token --cluster-id=xxx --region=cn-north-1 --project-id=xxx  # 生成 Token
hcloud cce token --cluster-id=xxx --region=cn-north-1 --project-id=xxx --token-only  # 仅输出 Token
```

| 参数 | 说明 |
|:-----|:-----|
| `--region` | 区域（必填） |
| `--project-id` | 项目 ID（必填） |
| `--cluster-id` | 集群 ID（必填） |
| `--ak` | 可选，访问密钥 ID（优先使用配置文件凭据） |
| `--sk` | 可选，秘密访问密钥 |
| `--security-token` | 可选，安全令牌（临时凭据） |
| `--sts-endpoint` | 可选，自定义 STS 端点 |
| `--token-only` | 可选，仅输出 Token 字符串 |

**更新 kubeconfig：**

```bash
hcloud cce update-kubeconfig --cluster-id=xxx --region=cn-north-1 --project-id=xxx
```

| 参数 | 说明 |
|:-----|:-----|
| `--region` | 区域（必填） |
| `--project-id` | 项目 ID（必填） |
| `--cluster-id` | 集群 ID（必填） |
| `--ak` | 可选，访问密钥 ID（优先使用配置文件凭据） |
| `--sk` | 可选，秘密访问密钥 |
| `--security-token` | 可选，安全令牌（临时凭据） |
| `--output` | 可选，kubeconfig 输出路径（默认 ~/.kube/config） |
| `--context-name` | 可选，kubeconfig 中的上下文名称 |
| `--user-name` | 可选，kubeconfig 中的用户名称 |
| `--external` | 可选，使用外部集群 API Server 地址 |
| `--external-tls-verify` | 可选，外部地址禁用 TLS 验证 |
| `--cce-endpoint` | 可选，自定义 CCE API 端点 |

### 凭据安全

CCE 子命令的凭据传递采用**多层安全机制**：

#### 凭据加密存储

KooCLI 使用 V2 加密配置，凭据加密存储在 `~/.hcloud/config.json`：

- 密码通过 KDF 生成 32 字节 MasterKey
- 使用 AES-256-GCM 算法加密凭据
- MasterKey 默认从 OS 密钥链（如 Windows Credential Manager、macOS Keychain、Linux libsecret）获取

#### OS 密钥链集成

| 操作系统 | 密钥链 |
|:---------|:-------|
| Windows | Windows Credential Manager |
| macOS | Keychain |
| Linux | libsecret / dbus |

#### 默认安全手段

- **进程内环境变量传递**：凭据最终通过进程内部环境变量传递给子命令，**不暴露在子命令的命令行参数中**
  - 如果通过 `--ak`/`--sk`/`--security-token` 传入，会从命令行提取后注入环境变量
  - 如果通过配置文件，凭据自动读取后注入环境变量
- **内存安全**：敏感数据在内存中使用后立即清零
- **最小权限**：仅获取必要权限的临时凭据

#### 临时凭据优先

推荐使用临时凭据（临时 AKSK + Security Token）访问 CCE 集群：

```bash
# 配置临时凭据
hcloud configure set --cli-profile=cce-temp \
    --cli-access-key=xxx --cli-secret-key=xxx --cli-security-token=xxx \
    --cli-region=cn-north-1

# 使用临时凭据访问集群
hcloud cce list-cluster --region=cn-north-1 --project-id=xxx --cli-profile=cce-temp
```

#### 在 CCE 上使用 AKSK

**基础 AKSK 模式：**

```bash
# 配置 AKSK 凭据
hcloud configure set --cli-profile=cce \
    --cli-access-key=xxx --cli-secret-key=xxx \
    --cli-region=cn-north-1

# 列出集群
hcloud cce list-cluster --region=cn-north-1 --project-id=xxx --cli-profile=cce
```

**ECS 委托模式（推荐在 ECS 上使用）：**

```bash
# 配置 ECS 委托（无需 AK/SK，ECS 实例自动获取临时凭据）
hcloud configure set --cli-profile=ecs-cce --cli-region=cn-north-1

# 访问集群
hcloud cce list-cluster --region=cn-north-1 --project-id=xxx --cli-profile=ecs-cce
```

> 前提条件：ECS 实例已配置 IAM 委托。详见 [在 ECS 上通过委托访问其他云服务](https://support.huaweicloud.com/bestpractice-iam/iam_0511.html)。

---

## ❓ 常见问题<a id="chang-jian-wen-ti"></a>

<details>
<summary>无法连接云服务，提示 "connect timeout"</summary>

检查网络连接和代理设置：

```bash
# 测试网络连通性
ping cfc.cn-north-1.myhuaweicloud.com

# 设置代理（如果需要，将示例地址替换为实际代理）
export HTTP_PROXY=http://your-proxy-server:port
export HTTPS_PROXY=http://your-proxy-server:port

# 增加超时时间
hcloud ECS NovaListServers --cli-connect-timeout=30
```

> **注意**：`your-proxy-server:port` 和 `port` 需要替换为您实际的代理服务器地址和端口。

</details>

<details>
<summary>输出中文乱码</summary>

设置语言环境：

```bash
# 通过命令行参数指定
hcloud --cli-lang=cn

# 或在配置文件 ~/.hcloud/config.json 中设置
# "language": "cn"
```

</details>

<details>
<summary>如何查看详细调试信息？</summary>

```bash
# 查看完整请求和响应
hcloud ECS NovaListServers --debug

# 试运行模式（不实际发送请求）
hcloud ECS NovaListServers --dryrun
```

</details>

<details>
<summary>认证失败，提示 "InvalidAccessKey" 或 "Signature does not match"</summary>

1. 检查凭据是否正确：
   ```bash
   hcloud configure show  # 查看当前配置（AK 会脱敏显示）
   ```

2. 确认 AK/SK 是否有效：[创建或查看访问密钥](https://support.huaweicloud.com/usermanual-hcli/hcli_09_001.html)
3. 如果使用临时凭据，确认 Security Token 未过期

4. 检查系统时间是否准确：
   ```bash
   date  # Linux/macOS
   Get-Date  # Windows PowerShell
   ```

</details>

<details>
<summary>如何更新到最新版本？</summary>

```bash
# 自动更新
hcloud update

# 手动更新：下载最新版本后替换原文件
# Linux/macOS
sudo cp hcloud /usr/local/hcloud/hcloud

# Windows：替换安装目录下的 hcloud.exe
```

</details>

<details>
<summary>如何卸载 KooCLI？</summary>

```bash
# Linux/macOS
sudo rm -f /usr/local/hcloud/hcloud
sudo rm -f /usr/local/bin/hcloud
rm -rf ~/.hcloud

# Windows：删除安装目录和 %USERPROFILE%\.hcloud 文件夹
```

</details>

<details>
<summary>CCE 命令提示 "cluster not found"</summary>

1. 确认集群 ID 和区域是否正确：
   ```bash
   hcloud cce list-cluster --region=cn-north-1 --project-id=xxx
   ```

2. 确认 project-id 与集群所在项目一致

3. 检查是否有权限访问该集群

</details>

---

## 🛠️ 系统命令<a id="xi-tong-ming-ling"></a>

| 分类 | 命令 | 说明 |
|:-----|:-----|:-----|
| **配置** | `hcloud configure init` | 初始化配置项 |
| | `hcloud configure set` | 修改配置项参数 |
| | `hcloud configure show` | 查看配置项详情 |
| | `hcloud configure list` | 列出所有配置项 |
| | `hcloud configure delete` | 删除配置项 |
| | `hcloud configure clear` | 清除元数据缓存 |
| | `hcloud configure sso` | SSO 登录 |
| | `hcloud configure test` | 测试配置项格式 |
| | `hcloud configure rotate-key` | 轮换配置文件加密密钥 |
| **工具** | `hcloud version` | 查看版本号 |
| | `hcloud update` | 更新到最新版本 |
| | `hcloud auto-complete on` | 开启 Shell 自动补全 |
| | `hcloud auto-complete off` | 关闭 Shell 自动补全 |
| **元数据** | `hcloud meta clear` | 清除缓存的元数据 |
| | `hcloud meta download` | 下载离线元数据包 |
| **日志** | `hcloud log set` | 设置日志配置 |
| | `hcloud log show` | 查看日志配置 |
| **模板** | `hcloud template list` | 列出可用模板 |
| | `hcloud template download` | 下载模板 |

<details>
<summary>📝 日志配置详情</summary>

日志按 `level` 指定的级别记录，单文件达到 `max-file-size` 时滚动切割，最多保留 `max-file-num` 个文件，超过 `retention-period` 天的日志自动清理。

**参数说明：**

| 参数 | 说明 | 默认值 |
|:-----|:-----|:-------|
| `level` | 日志级别：info / warning / error | error |
| `max-file-size` | 单文件大小（MB），1-100 | 20 |
| `max-file-num` | 保留文件数，0 表示保留所有 | 3 |
| `retention-period` | 保留天数，0 表示永久保留 | 0 |

所有日志文件统一存储在用户主目录下的配置目录中：

| 参数 | 说明 | 默认值 |
|:-----|:-----|:-------|
| `level` | 日志级别：info / warning / error | error |
| `max-file-size` | 单文件大小（MB），1-100 | 20 |
| `max-file-num` | 保留文件数，0 表示保留所有 | 3 |
| `retention-period` | 保留天数，0 表示永久保留 | 0 |

**日志文件路径：**

| Linux | macOS | Windows |
|:------|:------|:--------|
| `~/.hcloud/log` | `~/.hcloud/log` | `%USERPROFILE%\.hcloud\log` |
</details>

---