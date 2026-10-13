# CLI 系统参数

以下参数对所有云服务命令通用，各操作文档的"CLI 系统参数"均引用本文件。

## 系统参数

```text
【认证】
  --cli-mode
    optional    string    指定认证模式：AKSK/Token/Account 等
  --cli-access-key
    optional    string    指定 Access Key
  --cli-secret-key
    optional    string    指定 Secret Key
  --cli-security-token
    optional    string    临时 AK/SK 对应的安全令牌
  --cli-x-auth-token
    optional    string    指定 Token
  --cli-user-name
    optional    string    IAM 用户名（Account 认证模式）
  --cli-password
    optional    string    IAM 用户密码（Account 认证模式）
  --cli-domain
    optional    string    IAM 用户所属账号名（Account 认证模式）
  --cli-auth-type
    optional    string    指定认证类型

【区域与接入点】
  --cli-region
    optional    string    当前可调用的区域。若命令中未输入，将使用当前配置项中的cli-region
  --cli-endpoint
    optional    string    指定云服务的接入地址

【项目与租户】
  --cli-project-id
    optional    string    项目 ID。若命令中未输入，将根据认证信息获取或使用配置项中的cli-project-id
  --cli-domain-id
    optional    string    租户（账号）ID
  --cli-x-project-id
    optional    string    请求头 X-Project-Id 值

【配置项与模式】
  --cli-profile
    optional    string    指定配置项名称。若命令中未输入，将使用当前配置项
  --cli-source-profile
    optional    string    委托认证依赖的源配置项

【委托】
  --cli-agency-name
    optional    string    委托名称
  --cli-agency-domain-id
    optional    string    委托方租户 ID
  --cli-agency-domain-name
    optional    string    委托方租户名称

【输出】
  --cli-output
    optional    string    输出格式：json / table / tsv
  --cli-query
    optional    string    JMESPath 查询表达式
  --cli-output-rows
    optional    string    表格输出行筛选
  --cli-output-cols
    optional    string    表格输出列筛选
  --cli-output-num
    optional    integer    输出条数
  --cli-json-filter
    optional    string    json 输出过滤

【连接与超时】
  --cli-read-timeout
    optional    integer    读取超时时间（秒）
  --cli-connect-timeout
    optional    integer    连接超时时间（秒）
  --cli-retry-count
    optional    integer    请求失败重试次数
  --cli-skip-secure-verify
    optional    boolean    是否跳过 HTTPS 证书校验

【请求输入】
  --cli-jsonInput
    optional    file    通过 JSON 文件传入请求参数（含 path/query/body/header/formData/cookie 分区）
  --cli-waiter
    optional    string    轮询等待参数（--cli-waiter=field:expect ...）

【其他】
  --cli-lang
    optional    string    语言：cn / en
  --cli-custom
    optional    string    自定义参数
  --help
    optional    boolean    查看命令帮助信息
  --debug
    optional    boolean    显示调试信息
  --dry-run
    optional    boolean    只打印请求信息，不实际发起请求
  --skeleton
    optional    boolean    生成 API 请求骨架文件
  --interactive
    optional    boolean    进入交互式模式
```

## 配置文件中参数

以下 CLI 系统参数与配置文件（`configure set` 设置的配置项）字段对应，**命令行参数（非空）优先级高于配置文件**，未传入时使用配置值；`--cli-profile` 用于选择生效的配置项：

> **指定与未指定的区别**：指定 `--cli-profile=xxx` 时使用该配置项；未指定时使用**当前配置项**（默认 `default`，每次执行 `configure set` 后更新为最近设置的配置项）。
> **`configure set` 添加配置时的区别**：指定 `--cli-profile=xxx` 时新增或修改 xxx 配置项，并将其设为当前配置项；
不指定时直接修改**当前配置项**（默认 `default`）。`configure set` 的参数说明见 [system_commands.md 中的 configure set 章节](system_commands.md#configure-set)。

```text
  --cli-profile
    optional    string    对应配置：name（配置项名称，用于选择生效的配置项）
  --cli-region
    optional    string    对应配置：region
  --cli-project-id
    optional    string    对应配置：projectId
  --cli-domain-id
    optional    string    对应配置：domainId
  --cli-mode
    optional    string    对应配置：mode（认证模式）
  --cli-access-key
    optional    string    对应配置：accessKeyId
  --cli-secret-key
    optional    string    对应配置：secretAccessKey
  --cli-security-token
    optional    string    对应配置：securityToken
  --cli-x-auth-token
    optional    string    对应配置：xAuthToken
  --cli-skip-secure-verify
    optional    boolean    对应配置：skipSecureVerify
  --cli-read-timeout
    optional    integer    对应配置：readTimeout
  --cli-connect-timeout
    optional    integer    对应配置：connectTimeout
  --cli-retry-count
    optional    integer    对应配置：retryCount
  --cli-agency-domain-id
    optional    string    对应配置：agencyDomainId
  --cli-agency-domain-name
    optional    string    对应配置：agencyDomainName
  --cli-agency-name
    optional    string    对应配置：agencyName
  --cli-source-profile
    optional    string    对应配置：sourceProfile
  --cli-auth-type
    optional    string    对应配置：authType
  --cli-custom
    optional    string    对应配置：customParam
```

其余系统参数（`--cli-lang`、`--cli-endpoint`、`--cli-jsonInput`、`--cli-output`、`--cli-query`、`--cli-waiter`、`--cli-x-project-id` 及 `--help`/`--debug`/`--dry-run`/`--skeleton`/`--interactive` 等）仅对当次命令生效，不写入配置文件。
