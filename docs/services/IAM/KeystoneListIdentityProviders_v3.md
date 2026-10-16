# KeystoneListIdentityProviders

该接口可以用于查询身份提供商列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/OS-FEDERATION/identity_providers`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM KeystoneListIdentityProviders/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  identity_providers.[N].sso_type
    string    身份提供商类型。当前支持virtual_user_sso和iam_user_sso两种。当返回为空字符串或者null时，默认为缺省类型virtual_user_sso类型。
  identity_providers.[N].id
    string    身份提供商ID。
  identity_providers.[N].description
    string    身份提供商描述信息。
  identity_providers.[N].enabled
    boolean    身份提供商是否启用，true为启用，false为停用，默认为false。
  identity_providers.[N].remote_ids.[N]
    array<string>    身份提供商的联邦用户ID列表。
  identity_providers.[N].links.self
    string    身份提供商的资源链接地址。
  identity_providers.[N].links.protocols
    string    协议的资源链接地址。
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "identity_providers": [
    {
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
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
