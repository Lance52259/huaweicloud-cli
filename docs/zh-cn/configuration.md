# 配置与凭证

配置文件是华为云CLI与华为云服务交互的基础。本手册从 Profile 数据结构出发，系统介绍认证凭据的设置与管理流程，并涵盖六种认证模式的适用场景及运行时参数的高级配置方法。

- **基础配置**：配置文件结构、配置管理命令、初始化、查看、创建与修改、删除、验证配置
- **认证模式**：AK/SK长期密钥、临时安全凭证、IAM Token认证、委托认证、ECS实例角色、SSO单点登录
- **高级特性**：自定义参数、超时与重试控制、SSL证书验证

---

## 配置文件结构

华为云CLI 采用 Profile 机制管理认证信息，支持同时保存多个配置并在执行命令时灵活切换。所有配置信息默认保存在 `~/.hcloud/config.json` 文件中。

> 该文件包含敏感信息（如 AK/SK），默认访问权限为 `-rw-------`（600）。

配置文件采用 JSON 格式，顶层结构如下：

```json
{
  "language": "cn",
  "warning": "true",
  "current": "default",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "{your_plain_access_key}",
      "secretAccessKey": "{your_plain_secret_key}",
      "region": "cn-north-4",
      "projectId": "",
      "domainId": "",
      "skipSecureVerify": "false",
      "readTimeout": 10,
      "connectTimeout": 5,
      "retryCount": 0
    }
  ]
}
```

主要字段说明：

- `language`：CLI 输出语言，可选值为 `cn`（中文）或 `en`（英文）
- `warning`：是否显示警告信息，取值为 `true` 或 `false`
- `current`：当前激活的配置名称。执行命令时若未指定 `--cli-profile`，则使用该配置
- `profiles`：配置数组，每个配置包含认证信息和运行时参数

---

## 配置管理命令

配置管理是 CLI 的核心系统功能，负责维护与华为云服务交互所需的认证信息和运行时参数。这些配置以 Profile 为单位，每个 Profile 包含访问密钥、默认区域、超时设置等完整的环境上下文。
通过 `hcloud configure` 子命令，用户可以初始化、查看、修改、删除和验证这些配置项，确保 CLI 在不同场景下都能正确调用华为云 API。

下表按功能分组列出所有子命令：

| 功能 | 命令                     | 说明 |
|------|------------------------|------|
| 初始化 | `hcloud configure init` | 以交互式问答引导用户输入 AK/SK、Region 等信息，适合首次使用时配置 |
| 创建与修改 | `hcloud configure set` | 创建新配置或修改已有配置的特定字段，支持非交互式操作，适合脚本调用 |
| 查看 | `hcloud configure list` | 列出所有已保存的配置名称及摘要信息 |
| 查看 | `hcloud configure show` | 查看指定配置的完整详情，包括认证方式、运行时参数等 |
| 删除 | `hcloud configure delete` | 删除指定的单个配置 |
| 删除 | `hcloud configure clear` | 清除所有已保存的配置，通常在重新初始化或安全审计时使用 |
| 验证 | `hcloud configure test` | 验证配置文件的格式是否正确，防止因配置错误导致命令执行失败 |
| SSO | `hcloud configure sso` | 配置单点登录（SSO）认证，详见后文 [SSO 单点登录](#sso-单点登录) |

### 交互式初始化

首次使用 CLI 时，建议通过 `hcloud configure init` 进行初始化。该命令以交互式问答的方式引导用户完成基础配置：

```bash
hcloud configure init
开始初始化配置,其中"Secret Access Key"输入内容匿名化处理,获取参数可参考'https://support.huaweicloud.com/usermanual-hcli/hcli_09.html'
Access Key ID [required]: HPUAZ2KNRXKSPULNRX48                                                                                                                                                                                                                                                                       
Secret Access Key [required]: ****
Secret Access Key (again): ****
Region: cn-north-4
```

初始化过程中会依次提示输入以下信息：

- **Access Key ID**（必填）：华为云账号的访问密钥 ID
- **Secret Access Key**（必填）：对应的访问密钥，输入时不回显，并要求再次输入以确认
- **Region**（可选）：默认区域，如 `cn-north-4`（北京四）、`cn-east-3`（上海一）等

初始化完成后，CLI 会自动创建一个名为 `default` 的配置，并将其设为当前激活配置。

### 创建与修改配置

`hcloud configure set` 命令支持以非交互式方式创建新配置或修改已有配置，适合在脚本中调用。

在创建新配置时，需要通过命令行参数指定所有必要字段（如认证模式、访问密钥、区域等）。

```bash
# 创建新的配置，名称为production
hcloud configure set \
  --cli-profile=production \
  --cli-mode=AKSK \
  --cli-access-key={your_plain_access_key} \
  --cli-secret-key={your_plain_secret_key} \
  --cli-region=cn-south-1
```

而修改已有配置时，只需指定要变更的参数，其余字段保持原值不变：

```bash
# 修改已有配置的某个字段
hcloud configure set --cli-profile=production --cli-region=cn-east-3
```

若执行命令时未指定 `--cli-profile` 参数，CLI 将默认修改当前激活配置（即配置文件中的 `current` 字段所指向的配置项）。

### 查看配置列表与详情

使用 `hcloud configure list` 可以查看所有已保存的配置摘要，该命令输出每个配置的名称、认证模式、Region 等关键信息，便于快速了解当前有哪些可用配置。

```bash
hcloud configure list
{
  "current": "production",
  ...
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "AKIA****MPLE",
      "secretAccessKey": "****",
      "securityToken": "***",
      "region": "cn-north-4",
      ...
    },
    {
      "name": "production",
      "mode": "AKSK",
      "accessKeyId": "AKIA****EBLC",
      "secretAccessKey": "****",
      "securityToken": "***",
      "region": "cn-south-1",
      ...
    }
  ]
]
```

如需查看某个配置的完整详情（包括所有运行时参数），使用 `hcloud configure show`：

```bash
hcloud configure show --cli-profile=default
{
  "name": "default",
  "mode": "AKSK",
  "accessKeyId": "AKIA***********MPLE",
  "secretAccessKey": "********",
  "region": "cn-north-4",
  "projectId": "",
  "domainId": "",
  "skipSecureVerify": "false",
  "readTimeout": 10,
  "connectTimeout": 5,
  "retryCount": 0
}
```

如果不指定 `--cli-profile`，则默认显示当前激活配置（current对应的配置）的详情。

> 出于安全考虑，两个命令都会对 AK/SK 等敏感信息进行脱敏处理，仅显示部分字符。

### 删除配置

当某个配置不再使用时，可通过 `hcloud configure delete` 将其移除：

```bash
hcloud configure delete --cli-profile=old-profile
```

需注意以下行为：

- 若删除的是当前激活配置（即 `current` 字段指向的配置），CLI 会自动将第一个剩余配置设为新的当前配置
- 若删除后无任何配置残留，`current` 字段会被清空

在某些场景下（如环境重建、安全审计），可能需要彻底清除所有已保存的配置。此时可使用 `hcloud configure clear` 批量移除所有配置：

```bash
hcloud configure clear
```

该命令会删除整个 `~/.hcloud/config.json` 文件。执行前会提示确认，此操作不可恢复。

### 配置文件格式校验

当怀疑配置文件损坏或格式有误时，可使用 `hcloud configure test` 命令检查配置文件的完整性。若文件格式正确，命令输出如下：

```bash
hcloud configure test
The configuration file has the correct format.
```

该命令仅读取并解析 `~/.hcloud/config.json`，不会发起任何网络请求。若文件存在 JSON 语法错误或必要字段缺失，CLI 会在终端输出错误信息，包括解析失败的具体位置和原因。

---

## 认证模式

华为云CLI支持多种认证模式，适用于不同的使用场景和安全需求。通过 `--cli-mode` 参数指定认证模式，或在配置文件中通过 `mode` 字段设置。

### AK/SK长期密钥

AK/SK（Access Key / Secret Key）是最常用的认证方式，适用于长期使用、自动化脚本和 CI/CD 场景。

配置示例：

```bash
hcloud configure set \
  --cli-profile=my-aksk \
  --cli-mode=AKSK \
  --cli-access-key={your_plain_access_key} \
  --cli-secret-key={your_plain_secret_key} \
  --cli-region=cn-north-4
```

使用时，CLI 会使用 AK/SK 对请求进行 HMAC-SHA256 签名，发送到华为云 API 服务端进行验证。

> AK/SK 是长期有效的凭证，一旦泄露将面临较大安全风险。建议定期更换，并严格控制访问权限。生产环境中建议使用更安全的认证方式（如临时凭证或 SSO）。

### 临时安全凭证

STS（Security Token Service）支持签发临时 AK/SK 和 SecurityToken。使用临时凭证时，需在 AKSK 认证模式的基础上追加 `--cli-security-token` 参数：

```bash
hcloud configure set \
  --cli-profile=my-sts \
  --cli-mode=AKSK \
  --cli-access-key={your_plain_temporary_access_key} \
  --cli-secret-key={your_plain_temporary_secret_key} \
  --cli-security-token={your_plain_temporary_security_token} \
  --cli-region=cn-north-4
```

临时安全凭证包含：临时访问密钥 ID（临时AK）、临时访问密钥（临时SK）、安全令牌（Security Token），可通过调用 IAM 的 `CreateTemporaryAccessKeyByToken` 接口获取，默认有效期为 `15` 分钟。凭证过期后需重新获取并使用 `hcloud configure set` 命令更新配置。

### IAM Token认证

IAM Token 认证使用临时令牌进行身份验证，适用于已持有有效 Token 或需要短期会话的场景：

```bash
hcloud configure set \
  --cli-profile=my-token \
  --cli-mode=token \
  --cli-x-auth-token={your_plain_auth_token} \
  --cli-region=cn-north-4
```

Token 可通过调用 IAM 的 `KeystoneCreateUserTokenByPassword` 接口获取，默认有效期为 `24` 小时。凭证过期后需重新获取并使用 `hcloud configure set` 命令更新配置。

### 委托认证

委托（agency）模式允许一个账号委托另一个账号代为操作资源。该模式需要指定委托方信息和被委托方的凭证配置：

```bash
hcloud configure set \
  --cli-profile=delegated \
  --cli-mode=agency \
  --cli-agency-domain-id={domain_id_of_delegator} \
  --cli-agency-name=MyAgency \
  --cli-source-profile={delegatee_profile} \
  --cli-region=cn-north-4
```

委托认证的关键参数：

- `--cli-agency-domain-id` 或 `--cli-agency-domain-name`：委托方的账号 ID 或域名（二选一）
- `--cli-agency-name`：委托名称，由委托方在 IAM 中创建
- `--cli-source-profile`：被委托方的凭证配置名称，该配置必须已存在于 `config.json` 中，且包含有效的认证信息（AKSK 或 Token）

执行命令时，CLI 会先使用被委托方的凭证（`--cli-source-profile` 指向的配置中的 AK/SK 或 Token）调用 IAM 的 `assume_role` 接口，携带委托方的 Domain ID 和委托名称，换取临时 Token，再使用该 Token 调用目标 API 访问委托方的资源。

### ECS实例角色

ECS实例角色（ecsAgency）是一种无需配置密钥的认证方式，适用于运行在华为云 ECS 实例上的应用程序：

```bash
hcloud configure set --cli-profile=ecs-role --cli-mode=ecsAgency
```

该模式下，CLI 会向 `http://169.254.169.254/openstack/latest/securitykey` 发送请求，获取绑定到当前 ECS 实例的 IAM 角色所对应的临时 AK/SK 和 SecurityToken。

> ECS 实例角色认证要求：
> - CLI 必须运行在华为云 ECS 实例上
> - ECS 实例必须绑定了 IAM 角色
> - 实例内部网络能够访问元数据服务地址（169.254.169.254）

该方式的优点在于无需在实例上存储任何长期凭证，安全性更高。临时凭证由 ECS 元数据服务自动轮换，CLI 每次调用 API 时都会重新获取最新凭证。

### SSO单点登录

SSO（Single Sign-On）模式通过浏览器进行设备授权登录，使用华为云 Identity Center 服务实现企业级统一认证。该模式适用于企业内部多用户、多账号的管理场景。

#### 登录流程

SSO 登录采用 OAuth 2.0 设备授权码流程，具体步骤如下：

1. **配置 SSO Profile**：运行 `hcloud configure sso` 命令，按提示输入 SSO 起始 URL 和区域
2. **浏览器授权**：CLI 自动打开浏览器，跳转到 Identity Center 的登录页面
3. **用户认证**：用户在浏览器中完成身份认证（通常通过企业 SSO 系统）
4. **选择账号和权限集**：认证成功后，CLI 会列出用户可访问的账号和权限集，供用户选择
5. **获取凭证**：CLI 获取 AccessToken，并根据选择的账号和权限集申请 STS 临时凭证

完整登录示例：

```bash
hcloud configure sso --cli-profile=sso-profile
? Input SSO profile name [required]:  sso-profile
? Input SSO start URL [required]:  https://{your_identity_center_portal}  // 此 URL 由管理员在 IAM 身份中心控制台获取
? Input SSO region [required]:  cn-north-4
? Input Region:  cn-north-4

已打开浏览器页面，等待您完成 SSO 登录

Choose account name: (Use arrow keys)
❯ account-01
  account-02
  account-03

Choose permission set name: (Use arrow keys)
❯ AdminAccess
  ReadOnlyAccess
  CustomPolicy

SSO 登录成功
```

登录后，CLI 会将以下信息保存到配置文件中：

- SSO 参数：`startUrl`、`ssoRegion`、`accountName`、`permissionSetName`
- 认证信息：`clientIdAndSecret`、`accessTokenResult`、`accountId`、`agencyUrn`、`stsToken`（包含临时 AK/SK 和 SecurityToken）

#### 凭证自动刷新

SSO 模式下，CLI 会自动管理 STS Token 的生命周期：

- STS Token 有效期通常为 15 分钟
- 每次执行 API 调用前，CLI 会检查 STS Token 是否即将过期
- 如果 STS Token 过期但 AccessToken 仍有效（有效期通常为 1 小时），CLI 会使用 AccessToken 重新申请 STS Token
- 如果 AccessToken 已过期或即将过期（剩余时间不足 60 秒），CLI 会提示用户重新执行 SSO 登录

用户无需手动维护 STS Token 的有效性，但 AccessToken 过期后需要重新登录。

#### 登出

退出 SSO 会话，清除本地保存的认证信息：

```bash
hcloud configure sso --cli-profile=sso-profile --cli-operate=logout
```

登出后，下次使用需要重新执行登录流程。

---

## 高级特性

### 自定义参数

除了标准的认证和运行参数外，CLI 还支持为每个配置添加自定义参数，用于存储业务相关的元数据或扩展信息。
自定义参数通过交互式流程添加：

1. **输入参数名称**：为自定义参数指定一个键名
2. **选择是否加密**：输入 `y` 表示加密保存（值以密文存储，查看时其自定义参数的 `value` 显示为 `****`），输入 `N` 或不输入表示明文保存
3. **输入参数值**：若选择了加密，值会以不回显方式输入；否则明文可见

```bash
# 添加自定义参数（交互式）
hcloud configure set --cli-profile=default --cli-custom=true
1.请输入custom参数的名称: projectName
2.此custom参数值是否加密保存?(y/N): N
3.请输入custom参数的值: MyProject
此custom参数已保存,使用`Ctrl+C`可终止设置custom参数
1.请输入custom参数的名称: environment
2.此custom参数值是否加密保存?(y/N): N
3.请输入custom参数的值: production
此custom参数已保存,使用`Ctrl+C`可终止设置custom参数
^C
```

查看已保存的自定义参数：

```bash
hcloud configure show --cli-profile=default --cli-custom=true
{
  "environment": {
    "value": "production",
    "isEncrypted": false
  },
  "projectName": {
    "value": "MyProject",
    "isEncrypted": false
  }
}
```

删除指定的自定义参数：

```bash
hcloud configure delete --cli-profile=default --cli-custom=true --cli-custom-key=environment
```

> `--cli-custom-key` 仅支持 `hcloud configure delete` 命令，不能用于 `hcloud configure show`。

删除配置中的所有自定义参数：

```bash
hcloud configure delete --cli-profile=default --cli-custom=true
```

自定义参数以键值对形式存储在配置文件中，不影响 CLI 的核心功能，可用于脚本中的业务逻辑判断或元数据管理。
当自定义参数值选择加密保存时，在 `hcloud configure list` 和 `hcloud configure show` 中会以 `****` 脱敏显示。

### 超时与重试控制

CLI 支持为每个配置设置独立的超时和重试参数，以应对不同的网络环境和 API 响应时间：

```bash
hcloud configure set \
  --cli-profile=slow-network \
  --cli-connect-timeout=30 \
  --cli-read-timeout=60 \
  --cli-retry-count=3
```

参数说明：
- `--cli-connect-timeout`：连接超时时间（秒），默认 5 秒，建立 TCP 连接的最大等待时间
- `--cli-read-timeout`：读取超时时间（秒），默认 10 秒，建立连接后等待 API 响应的最大时间
- `--cli-retry-count`：请求失败时的重试次数，默认 0 次（不重试），取值范围 0-5

这些参数也可以在命令行中临时覆盖：

```bash
hcloud ECS ListCloudServers --cli-read-timeout=120 --cli-retry-count=2
```

命令行参数的优先级高于配置文件中的设置。

### SSL证书验证

默认情况下，CLI 会严格验证 HTTPS 连接的 SSL 证书。在某些特殊场景下（如使用自签名证书的测试环境），可以选择跳过证书验证：

```bash
hcloud configure set --cli-profile=test-env --cli-skip-secure-verify=true
```

> 跳过 SSL 验证会降低安全性，容易受到中间人攻击。仅在可信的测试环境中使用，生产环境中务必保持证书验证启用。
