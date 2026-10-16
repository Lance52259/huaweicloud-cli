# CreateUnscopeTokenByIdpInitiated

该接口可以用于通过IdP initiated的联邦认证方式获取unscoped token。

Unscoped token不能用来鉴权，若联邦用户需要使用token进行鉴权，请参考[获取联邦认证scoped token](https://support.huaweicloud.com/api-iam/iam_13_0604.html)获取scoped token。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。
> - 该接口支持在命令行侧调用，需要客户端使用IdP initiated的联邦认证方式获取SAMLResponse，并采用浏览器提交表单数据的方式，获取unscoped token。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3.0/OS-FEDERATION/tokens`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Idp-Id
    required    string    header    身份提供商ID。
  --SAMLResponse
    required    string    formData    在IdP认证成功后返回的响应体。详情请参见：[获取联邦认证unscoped token(IdP initiated)](https://support.huaweicloud.com/api-iam/iam_02_0003.html)。
```

## 请求示例

```bash
hcloud IAM CreateUnscopeTokenByIdpInitiated/v3 --cli-profile=profileName --X-Idp-Id=value --SAMLResponse=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  token.issued_at
    string    token产生时间。
  token.expires_at
    string    token到期时间。
  token.methods.[N]
    array<string>    获取token的方式。
  token.user.domain.name
    string    用户所属账号名。
  token.user.domain.id
    string    用户所属账号ID。
  token.user.id
    string    用户ID。
  token.user.name
    string    用户名称。
  token.user.OS-FEDERATION.groups.[N].id
    string    用户组ID。
  token.user.OS-FEDERATION.groups.[N].name
    string    用户组名称。
  token.user.OS-FEDERATION.identity_provider.id
    string    身份提供商ID。
  token.user.OS-FEDERATION.protocol.id
    string    协议ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "token": {
    "expires_at": "2020-02-13T14:21:34.042000Z",
    "issued_at": "2020-02-12T14:21:34.042000Z",
    "methods": [
      "mapped"
    ],
    "user": {
      "OS-FEDERATION": {
        "groups": [
          {
            "id": "06aa22601502cec4a23ac0084a74038f",
            "name": "admin"
          }
        ],
        "identity_provider": {
          "id": "ACME"
        },
        "protocol": {
          "id": "saml"
        }
      },
      "domain": {
        "id": "06ba0970a097acc0f36c0086bb6cfe0",
        "name": "IAMDomain"
      },
      "id": "LdUTYSC7zmJVIic3yaCbLBXDxPAdDxLg",
      "name": "FederationUser"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
