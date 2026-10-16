# CreateTokenWithIdToken

获取联邦认证token(OpenId Connect Id token方式)

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3.0/OS-AUTH/id-token/tokens`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Idp-Id
    required    string    header    身份提供商ID。
  --auth.id_token.id
    required    string    body    id_token的值
  --auth.scope.domain.id
    optional    string    body    domain id 或者 project id，与name字段至少存在一个。
  --auth.scope.domain.name
    optional    string    body    domain name 或者 project name，与id字段至少存在一个。
  --auth.scope.project.id
    optional    string    body    domain id 或者 project id，与name字段至少存在一个。
  --auth.scope.project.name
    optional    string    body    domain name 或者 project name，与id字段至少存在一个。
```

## 请求示例

1. 执行 `hcloud IAM CreateTokenWithIdToken/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateTokenWithIdToken/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth": {
      "id_token": {
        "id": "value"
      },
      "scope": {
        "domain": {
          "id": "value",
          "name": "value"
        },
        "project": {
          "id": "value",
          "name": "value"
        }
      }
    }
  }
}
```

```bash
hcloud IAM CreateTokenWithIdToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  token.expires_at
    string    过期时间。
  token.methods.[N]
    array<string>    获取token的方式，联邦用户默认为mapped。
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
  token.domain.id
    string    租户id。
  token.domain.name
    string    租户name。
  token.project.domain.id
    string    租户id。
  token.project.domain.name
    string    租户name。
  token.project.id
    string    project id
  token.project.name
    string    project name
  token.roles.[N].id
    string    role id
  token.roles.[N].name
    string    name id
  token.catalog.[N].id
    string    终端节点ID。
  token.catalog.[N].interface
    string    接口类型，描述接口在该终端节点的可见性。值为“public”，表示该接口为公开接口。
  token.catalog.[N].region
    string    终端节点所属区域。
  token.catalog.[N].region_id
    string    终端节点所属区域ID。
  token.catalog.[N].url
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
  "error_code": "IAM.0011",
  "error_msg": "Request body is invalid."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
