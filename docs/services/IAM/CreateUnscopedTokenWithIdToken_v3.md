# CreateUnscopedTokenWithIdToken

获取联邦认证token(OpenId Connect Id token方式)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/auth`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --idp_id
    required    string    path    身份提供商id。
  --protocol_id
    required    string    path    协议id。
```

## 请求示例

```bash
hcloud IAM CreateUnscopedTokenWithIdToken/v3 --cli-profile=profileName --idp_id=value --protocol_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  token.expires_at
    string    过期时间。
  token.methods.[N]
    array<string>    token获取方式，联邦认证默认为mapped。
  token.issued_at
    string    生成时间。
  token.user.OS-FEDERATION.identity_provider.id
    string    身份提供商id。
  token.user.OS-FEDERATION.protocol.id
    string    协议id。
  token.user.OS-FEDERATION.groups.[N].id
    string    用户组id。
  token.user.OS-FEDERATION.groups.[N].name
    string    用户组名。
  token.user.domain.id
    string    租户id。
  token.user.domain.name
    string    租户name。
  token.user.id
    string    user id。
  token.user.name
    string    user name。
  token.roles.[N].id
    string    role id。
  token.roles.[N].name
    string    name id。
  token.catalog.[N].id
    string    终端节点ID。
  token.catalog.[N].name
    string    服务名称。
  token.catalog.[N].type
    string    该接口所属服务。
  token.catalog.[N].endpoints.[N].id
    string    终端节点ID。
  token.catalog.[N].endpoints.[N].interface
    string    接口类型，描述接口在该终端节点的可见性。值为“public”，表示该接口为公开接口。
  token.catalog.[N].endpoints.[N].region
    string    终端节点所属区域。
  token.catalog.[N].endpoints.[N].region_id
    string    终端节点所属区域ID。
  token.catalog.[N].endpoints.[N].url
    string    终端节点的URL。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "token": {
    "expires_at": "2018-03-13T03:00:01.168000Z",
    "issued_at": "2018-03-12T03:00:01.168000Z",
    "methods": [
      "mapped"
    ],
    "user": {
      "OS-FEDERATION": {
        "groups": [
          {
            "id": "45a8c8f...",
            "name": "admin"
          }
        ],
        "identity_provider": {
          "id": "idptest"
        },
        "protocol": {
          "id": "oidc"
        }
      },
      "domain": {
        "id": "063bb260a480...",
        "name": "IAMDomain"
      },
      "id": "suvmgvUZc4PaCOEc...",
      "name": "FederationUser"
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": 400,
    "message": "Request parameter 'idp id' is invalid.",
    "title": "Bad Request"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "The request you have made requires authentication.",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": 403,
    "message": "You are not authorized to perform the requested action.",
    "title": "Forbidden"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": {
    "code": 404,
    "message": "Could not find %(target)s: %(target_id)s.",
    "title": "Not Found"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": {
    "code": 500,
    "message": "An unexpected error prevented the server from fulfilling your request.",
    "title": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
