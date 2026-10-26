# GetSecurityToken

该接口通过用户或者委托token来获取临时AK/SK和securitytoken，临时AK/SK和 securitytoken是系统颁发给用户的临时访问令牌，有效期为15分钟至24小时，过期后需要重新获取。临时AK/SK和securitytoken遵循权限最小化原则，可应用于临时访问OBS 等。使用临时AK/SK鉴权时，临时AK/SK和securitytoken必须同时使用，请求头中需要添加“x-security-token”字段。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /v3.0/OS-CREDENTIAL/securitytokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --auth.identity.assume_role.agency_name
    optional    string    body    委托名
  --auth.identity.assume_role.domain_id
    optional    string    body    租户ID
  --auth.identity.assume_role.domain_name
    optional    string    body    租户名
  --auth.identity.assume_role.duration-seconds
    optional    string    body    AK/SK和securitytoken的有效期，时间单位为秒。取值范围：15min~24h，默认为15min
  --auth.identity.assume_role.policy
    optional    object    body    用户自定义策略的信息，用于限制获取到的临时访问密钥和securitytoken的权限（当前仅OBS服务支持该限制）。如果填写此参数，则临时访问密钥和securitytoken的权限为：委托具有的权限和policy参数限制的权限交集。policy参数的字符个数不大于2048。
  --auth.identity.assume_role.session_user.name
    optional    string    body    用户名
  --auth.identity.methods.[N]
    optional    array<string>    body    安全Token请求方法
  --auth.identity.token.duration-seconds
    optional    string    body    AK/SK和securitytoken的有效期，时间单位为秒。取值范围：15min~24h，默认为15min
  --auth.identity.token.id
    optional    string    body    普通token
  --auth.scope.domain.id
    optional    string    body    指定租户ID
  --auth.scope.domain.name
    optional    string    body    指定租户名
  --auth.scope.project.id
    optional    string    body    指定项目ID
  --auth.scope.project.name
    optional    string    body    指定项目名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS GetSecurityToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS GetSecurityToken --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth": {
      "identity": {
        "assume_role": {
          "agency_name": "value",
          "domain_id": "value",
          "domain_name": "value",
          "duration-seconds": "value",
          "policy": "value",
          "session_user": {
            "name": "value"
          }
        },
        "methods": [
          {}
        ],
        "token": {
          "duration-seconds": "value",
          "id": "value"
        }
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS GetSecurityToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "credential": {
    "access": "xxx",
    "expires_at": "2025-06-11T09:37:00.445000Z",
    "secret": "xxxxxx",
    "securitytoken": "xxxxxxxxx"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": 400,
    "message": "Json data invalid or input parameter invalid",
    "title": "Bad Request"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": 403,
    "message": "X-Auth-Token is invalid",
    "title": "Forbidden"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_msg": "404 Route Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
