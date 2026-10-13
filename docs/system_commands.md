# 系统命令

KooCLI（`hcloud`）除云服务命令外，还支持以下系统命令，用于配置、日志、元数据、升级、版本与自动补全等管理操作。

命令格式：`hcloud <命令> [子命令] [--参数 参数值 ...]`

| 命令 | 说明 |
| --- | --- |
| [configure](#configure) | 配置管理（认证信息、区域、输出格式等） |
| [log](#log) | 日志管理 |
| [meta](#meta) | 离线元数据管理 |
| [update](#update) | 工具升级 |
| [version](#version) | 版本查看 |
| [auto-complete](#auto-complete) | 自动补全开关 |
| [template](#template) | 示例模板（仅中国站） |

> 参数名带 `--` 前缀；`--cli-` 前缀的参数为系统保留参数，云服务命令中同样适用。

## configure

配置管理命令，支持初始化、设置、查看、删除、列出、测试、清除与 SSO 登录等子命令。

```bash
hcloud configure <init|set|show|delete|list|test|clear|sso> [--参数 参数值 ...]
```

### configure init

交互式引导完成首次配置（AK/SK、区域、语言、输出格式等）。

```bash
hcloud configure init
```

### configure set

设置指定配置项（`profile`）下的认证与系统参数。

```bash
hcloud configure set --cli-profile=profileName --cli-region=cn-north-4 --cli-access-key=xxxx --cli-secret-key=xxxx
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-profile | string | 是 | 配置项名称 |
| --cli-mode | string | 否 | 认证模式：AKSK / Token / Account 等 |
| --cli-region | string | 否 | 区域（如 cn-north-4） |
| --cli-access-key | string | 否 | Access Key |
| --cli-secret-key | string | 否 | Secret Key |
| --cli-security-token | string | 否 | 临时 AK/SK 对应的安全令牌 |
| --cli-x-auth-token | string | 否 | Token |
| --cli-lang | string | 否 | 语言：cn / en |
| --cli-project-id | string | 否 | 项目 ID |
| --cli-domain-id | string | 否 | 租户（账号）ID |
| --cli-custom | bool | 否 | 是否使用自定义（custom）参数 |
| --cli-read-timeout | int | 否 | 读取超时时间（秒） |
| --cli-connect-timeout | int | 否 | 连接超时时间（秒） |
| --cli-retry-count | int | 否 | 请求失败重试次数 |
| --cli-skip-secure-verify | bool | 否 | 是否跳过 HTTPS 证书校验 |
| --cli-agency-name | string | 否 | 委托名称 |
| --cli-agency-domain-name | string | 否 | 委托方租户名称 |
| --cli-agency-domain-id | string | 否 | 委托方租户 ID |
| --cli-source-profile | string | 否 | 委托认证依赖的源配置项 |
| --cli-warning | bool | 否 | 是否显示告警信息 |
| --cli-auth-encrypt | bool | 否 | 是否加密存储认证信息 |
| --cli-agree-privacy-statement | bool | 否 | 是否同意隐私声明（部分站点必填） |
| --cli-sso-start-url | string | 否 | SSO 起始 URL（SSO 站点） |
| --cli-sso-region | string | 否 | SSO 区域（SSO 站点） |

### configure show

查看指定配置项的配置内容。

```bash
hcloud configure show --cli-profile=profileName
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-profile | string | 否 | 配置项名称（缺省为当前配置项） |
| --cli-custom | bool | 否 | 是否展示 custom 参数 |
| --cli-output | string | 否 | 输出格式：json / table / tsv |
| --cli-query | string | 否 | JMESPath 查询表达式 |
| --cli-output-rows | string | 否 | 表格输出行筛选 |
| --cli-output-cols | string | 否 | 表格输出列筛选 |
| --cli-output-num | int | 否 | 输出条数 |
| --cli-json-filter | string | 否 | json 输出过滤 |

### configure delete

删除指定配置项。

```bash
hcloud configure delete --cli-profile=profileName
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-profile | string | 是 | 配置项名称 |
| --cli-custom | bool | 否 | 是否删除 custom 参数 |
| --cli-custom-key | string | 否 | 删除指定 custom 参数名 |

### configure list

列出全部配置项。

```bash
hcloud configure list --cli-output=table --cli-query=profiles
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-custom | bool | 否 | 是否展示 custom 参数 |
| --cli-output | string | 否 | 输出格式：json / table / tsv |
| --cli-query | string | 否 | JMESPath 查询表达式 |
| --cli-output-rows | string | 否 | 表格输出行筛选 |
| --cli-output-cols | string | 否 | 表格输出列筛选 |
| --cli-output-num | int | 否 | 输出条数 |
| --cli-json-filter | string | 否 | json 输出过滤 |

### configure test

校验当前配置项是否可以正常调用云服务。

```bash
hcloud configure test
```

### configure clear

清除本地全部配置（含 custom 参数）。

```bash
hcloud configure clear
```

### configure sso

SSO（单点登录）登录/退出（仅支持 SSO 的站点）。

```bash
hcloud configure sso --cli-operate=login --cli-sso-start-url=xxx --cli-sso-region=xxx
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-operate | string | 是 | 操作：login / logout |
| --cli-sso-start-url | string | 否 | SSO 起始 URL |
| --cli-sso-region | string | 否 | SSO 区域 |
| --cli-sso-account-name | string | 否 | SSO 账号名 |
| --cli-sso-permission-set-name | string | 否 | SSO 权限集名称 |
| --cli-profile | string | 否 | 配置项名称 |
| --cli-skip-secure-verify | bool | 否 | 是否跳过 HTTPS 证书校验 |
| --cli-read-timeout | int | 否 | 读取超时时间（秒） |
| --cli-connect-timeout | int | 否 | 连接超时时间（秒） |

## log

日志管理：查看与设置日志级别、文件大小、文件数量与保留天数。

```bash
hcloud log <show|set> [--参数 参数值 ...]
```

### log show

查看当前日志配置。

```bash
hcloud log show
```

### log set

设置日志参数。

```bash
hcloud log set --level=info --max-file-size=100 --max-file-num=10 --retention-period=7
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --level | string | 否 | 日志级别（如 debug / info / warn / error） |
| --max-file-size | int | 否 | 单个日志文件大小上限（MB） |
| --max-file-num | int | 否 | 日志文件保留数量 |
| --retention-period | int | 否 | 日志保留天数 |

## meta

离线元数据管理（离线模式依赖本地内置元数据）。

```bash
hcloud meta <clear|download> [--参数 参数值 ...]
```

### meta clear

清除本地元数据。

```bash
hcloud meta clear
```

### meta download

从远端下载并更新本地元数据。

```bash
hcloud meta download
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-profile | string | 否 | 配置项名称 |
| --cli-skip-secure-verify | bool | 否 | 是否跳过 HTTPS 证书校验 |
| --cli-read-timeout | int | 否 | 读取超时时间（秒） |
| --cli-connect-timeout | int | 否 | 连接超时时间（秒） |

## update

升级 CLI 工具到最新版本。

```bash
hcloud update
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-profile | string | 否 | 配置项名称 |
| --cli-skip-secure-verify | bool | 否 | 是否跳过 HTTPS 证书校验 |
| --cli-read-timeout | int | 否 | 读取超时时间（秒） |
| --cli-connect-timeout | int | 否 | 连接超时时间（秒） |

## version

查看 CLI 版本与版权信息。

```bash
hcloud version
```

## auto-complete

开启/关闭命令自动补全（需 shell 支持）。

```bash
hcloud auto-complete <on|off>
```

### auto-complete on

开启自动补全（并输出 shell 配置指引）。

```bash
hcloud auto-complete on
```

### auto-complete off

关闭自动补全。

```bash
hcloud auto-complete off
```

## template

示例模板管理（仅中国站支持）：列出与下载官方示例模板。

```bash
hcloud template <list|download> [--参数 参数值 ...]
```

### template list

列出全部示例模板。

```bash
hcloud template list --cli-output=table --cli-query=templates
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --cli-profile | string | 否 | 配置项名称 |
| --cli-skip-secure-verify | bool | 否 | 是否跳过 HTTPS 证书校验 |
| --cli-output | string | 否 | 输出格式：json / table / tsv |
| --cli-query | string | 否 | JMESPath 查询表达式 |
| --cli-output-rows | string | 否 | 表格输出行筛选 |
| --cli-output-cols | string | 否 | 表格输出列筛选 |
| --cli-output-num | int | 否 | 输出条数 |
| --cli-json-filter | string | 否 | json 输出过滤 |
| --cli-read-timeout | int | 否 | 读取超时时间（秒） |
| --cli-connect-timeout | int | 否 | 连接超时时间（秒） |

### template download

下载指定示例模板到本地。

```bash
hcloud template download --template-id=xxx [--download-path=/tmp/template]
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| --template-id | string | 是 | 模板 ID |
| --download-path | string | 否 | 下载保存路径 |
| --cli-profile | string | 否 | 配置项名称 |
| --cli-skip-secure-verify | bool | 否 | 是否跳过 HTTPS 证书校验 |
| --cli-read-timeout | int | 否 | 读取超时时间（秒） |
| --cli-connect-timeout | int | 否 | 连接超时时间（秒） |
