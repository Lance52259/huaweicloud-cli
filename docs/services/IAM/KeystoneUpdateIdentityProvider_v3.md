# KeystoneUpdateIdentityProvider

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)更新身份提供商。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PATCH /v3/OS-FEDERATION/identity_providers/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    待更新的身份提供商ID。
  --identity_provider.description
    optional    string    body    身份提供商描述信息。
  --identity_provider.enabled
    optional    boolean    body    身份提供商是否启用，true为启用，false为停用，默认为false。
```

## 请求示例

```bash
hcloud IAM KeystoneUpdateIdentityProvider/v3 --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "identity_provider": {
    "description": "Stores ACME identities.",
    "enabled": false,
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
