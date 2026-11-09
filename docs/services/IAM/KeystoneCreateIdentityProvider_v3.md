# KeystoneCreateIdentityProvider

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)注册身份提供商。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3/OS-FEDERATION/identity_providers/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    待注册的身份提供商ID。
  --identity_provider.description
    optional    string    body    身份提供商描述信息。
  --identity_provider.enabled
    optional    boolean    body    身份提供商是否启用，true为启用，false为停用，默认为false。
  --identity_provider.sso_type
    optional    string    body    身份提供商类型。当前支持virtual_user_sso和iam_user_sso两种，缺省配置默认为virtual_user_sso类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM KeystoneCreateIdentityProvider/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneCreateIdentityProvider/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "identity_provider": {
      "description": "Stores ACME identities.",
      "enabled": true,
      "sso_type": "iam_user_sso"
    }
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM KeystoneCreateIdentityProvider/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  identity_provider.sso_type
    string    身份提供商类型。当前支持virtual_user_sso和iam_user_sso两种。当返回为空字符串或者null时，默认为缺省类型virtual_user_sso类型。
  identity_provider.id
    string    身份提供商ID。
  identity_provider.description
    string    身份提供商描述信息。
  identity_provider.enabled
    boolean    身份提供商是否启用，true为启用，false为停用，默认为false。
  identity_provider.remote_ids.[N]
    array<string>    身份提供商的联邦用户ID列表。
  identity_provider.links.self
    string    身份提供商的资源链接地址。
  identity_provider.links.protocols
    string    协议的资源链接地址。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "identity_provider": {
    "description": "Stores ACME identities.",
    "enabled": true,
    "id": "ACME",
    "links": {
      "protocols": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME/protocols",
      "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME"
    },
    "remote_ids": [],
    "sso_type": "iam_user_sso"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
