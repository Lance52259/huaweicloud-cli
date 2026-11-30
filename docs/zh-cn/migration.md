# 从 KooCLI 迁移配置

本文档介绍如何从原有的 KooCLI（闭源版本）迁移至当前开源的华为云CLI。迁移涉及二进制替换与配置文件适配两部分内容。

---

## 开源说明

华为云CLI 是原 KooCLI 的开源版本，源代码托管于 [GitHub](https://github.com/huaweicloud/huaweicloud-cli)，采用双重许可协议：

| 类别 | 许可证 |
|------|--------|
| 源代码 | [MIT License](../LICENSE) |
| 文档 | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/deed.zh) |

开源后的华为云CLI 支持除 OBS 服务操作外的全部原有功能，包括 AK/SK、临时凭证、委托、SSO 等多种认证模式，以及智能补全、查询过滤、多格式输出、异步任务等待等核心能力。
社区可通过提交 [Issue](https://github.com/huaweicloud/huaweicloud-cli/issues) 反馈问题或通过 [Pull Request](https://github.com/huaweicloud/huaweicloud-cli/pulls) 参与贡献。

---

## 变更概览

| 维度              | 闭源 KooCLI                                       | 开源 华为云CLI                                       |
|-----------------|-------------------------------------------------|-------------------------------------------------|
| 二进制名称           | `hcloud` / `hcloud.exe`                         | `hcloud` / `hcloud.exe`（不变）                     |
| 配置路径            | `~/.hcloud/config.json`                         | `~/.hcloud/config.json`（不变）                     |
| 加密相关文件          | `~/.hcloud/cipher.json`、`~/.hcloud/root/`       | 无（已移除）                                          |
| 凭证存储方式          | AK/SK 加密存储（密文）                                  | AK/SK 明文存储                                      |
| 顶层加密字段          | `crypter`、`authEncrypt`、`localDea`、`nonce`      | 无（已移除）                                          |
| 元数据验证模式字段     | `offline`                                       | 无（已移除，已内置元数据）                                   |
| 隐私协议字段          | `agreePrivacy`                                  | `agreePrivacy`（不变）                              |
| 认证模式            | AKSK、Agency、XAuthToken、EcsAgency、SSO、AssumeRole | AKSK、Agency、XAuthToken、EcsAgency、SSO、AssumeRole |
| 是否跳过https请求证书验证 | 默认跳过（`"true"`）                                  | 默认不跳过（`"false"`）                                |
| 源码可见性           | 闭源                                              | 开源（GitHub）                                      |
| OBS 服务          | 支持                                              | 不支持                                             |

---

## 配置文件差异详解

两个版本的配置文件均位于 `~/.hcloud/config.json`，但数据结构存在差异。

### 闭源KooCLI配置格式

```json
{
  "crypter": "<加密标识>",
  "nonce": "<加密随机数>",
  "localDea": "intl",
  "authEncrypt": "true",
  "language": "cn",
  "offline": "false",
  "agreePrivacy": "false",
  "warning": "true",
  "current": "default",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "<加密后的AK密文>",
      "secretAccessKey": "<加密后的SK密文>",
      "securityToken": "",
      "region": "cn-north-4",
      "projectId": "",
      "domainId": "",
      "skipSecureVerify": "true",
      "readTimeout": 10,
      "connectTimeout": 5,
      "retryCount": 0
    }
  ]
}
```

特征字段：

- `crypter`：加密标识
- `nonce`：加密随机数
- `localDea`：加密组件标识
- `authEncrypt`：加密开关，值为 `"true"` 表示启用凭证加密
- `offline`：离线模式开关

> 当 `authEncrypt` 为 `"true"` 时，`accessKeyId` 和 `secretAccessKey` 存储的是 Base64 编码的密文，而非明文密钥。

### 开源华为云CLI配置格式

```json
{
  "language": "cn",
  "agreePrivacy": "false",
  "warning": "true",
  "current": "default",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "<20位明文AK>",
      "secretAccessKey": "<40位明文SK>",
      "securityToken": "",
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

主要变化：

- 凭据 AK、SK **明文化**：闭源KooCLI配置文件中 `accessKeyId` / `secretAccessKey` 存储加密密文，开源华为云CLI 改为明文存储
- **移除** 5 个顶层字段：`crypter`（加密相关）、`nonce`（加密相关）、`localDea`、`authEncrypt`、`offline`（离线模式）
- `skipSecureVerify` 默认值由 `"true"` 改为 `"false"`

---

## 迁移步骤

### 步骤 1. 备份原有配置

在替换二进制文件前，先备份当前的配置文件：

```bash
# Linux / macOS
cp ~/.hcloud/config.json ~/.hcloud/config.json.bak

# Windows (PowerShell)
Copy-Item "$env:USERPROFILE\.hcloud\config.json" "$env:USERPROFILE\.hcloud\config.json.bak"
```

### 步骤 2. 替换二进制文件

下载华为云CLI 对应平台的安装包，解压后替换原有的 `hcloud` 二进制文件。具体安装方式参见[安装与升级](installation.md)。

### 步骤 3. 重新初始化配置

由于闭源 KooCLI 配置文件中的 AK/SK 为加密密文，新版本无法直接解密使用。**需要重新配置凭证**。

推荐通过交互式初始化重新创建配置：

```bash
hcloud configure init
```

按提示输入明文 AK/SK 和 Region，CLI 将自动创建符合开源华为云CLI 格式要求的配置。

> 首次运行时会提示同意《华为云隐私政策声明》，通过自动化场景使用时可添加 `--cli-agree-privacy-statement=true` 跳过交互确认。

### 步骤 4. 验证配置

**检查配置文件：**

查看配置文件（~/.hcloud/config.json）内容，验证以下参数是否符合预期：

1. **顶层字段变化**：不再包含 `crypter`、`nonce`、`localDea`、`authEncrypt`、`offline`
2. **`skipSecureVerify` 默认值**：新配置中该字段值为 `"false"`（KooCLI 默认为 `"true"`）
3. **AK/SK 明文且原文显示**：`accessKeyId` 和 `secretAccessKey` 与初始化或设置输入保持一致，未加密或base64编码

**功能验证：**

执行任意 API 调用测试凭证是否可用：

```bash
hcloud ECS ListFlavors --project_id={your_project_id}
```

若返回正常结果，则迁移完成。

---

## 常见问题

### 直接使用旧配置文件会怎样？

华为云CLI 启动时会检测配置文件是否同时包含 `authEncrypt`（值为 `"true"`）以及 `localDea` 或 `nonce` 中的至少一个。若满足此组合条件，则判定为旧版加密配置，CLI 将采取以下行为：

- **加载配置**：CLI 仍可正常加载配置文件结构，但执行CLI相关命令时终端会输出警告提示
- **调用云服务**：AK/SK 等认证信息为加密密文，当前版本无法解密使用，在调用云服务 API 时，CLI 会直接阻断请求并返回错误，提示需要重新初始化凭证（ECS 实例角色模式 `EcsAgency` 除外，因其不依赖本地 AK/SK）

建议不要直接沿用旧配置，而是通过 `hcloud configure init` 重新初始化。

### 原自定义参数（Custom Parameters）能否保留？

可以。自定义参数（`customParam`）以明文键值对存储，不受加密格式变更影响。若旧配置文件中包含自定义参数，在新版本加载后仍可读出。但由于 KooCLI 加密配置整体不可用，建议在重新初始化后通过 `hcloud configure set --cli-custom=true` 重新添加所需的自定义参数。

### 多个 Profile 如何迁移？

若旧配置中包含多个 Profile，需逐个重新创建。可使用 `hcloud configure set` 非交互式命令进行配置：

```bash
hcloud configure set \
  --cli-profile=production \
  --cli-mode=AKSK \
  --cli-access-key=<plain_access_key> \
  --cli-secret-key=<plain_secret_key> \
  --cli-region=cn-north-4
```

### SSO 配置是否需要迁移？

是的。由于闭源 KooCLI 的加密配置整体不可用，SSO 凭证也需要重新获取。请执行 `hcloud configure sso` 重新完成 SSO 登录。详见[配置与凭证](configuration.md#sso-单点登录)。
