# QueryUserList

该接口用于查询用户列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    integer    query    用户所属的domain ID。
  --enabled
    optional    boolean    query    是否启用用户，true为启用，false为停用，默认为true。
  --name
    optional    string    query    用户名。如果包含中文或特殊字符，需要UrlEncode编码。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryUserList --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://sample.domain.com/v3/users?domain_id=88b16b6440684467b8825d7d96e154d8\u0026enabled=false"
  },
  "users": [
    {
      "default_project_id": "263fd9",
      "description": "james1234",
      "domain_id": "88b16b6440684467b8825d7d96e154d8",
      "enabled": false,
      "id": "6d8b04e3bf99445b8f76300903e5bf32",
      "links": {
        "self": "https://sample.domain.com/v3/users/6d8b04e3bf99445b8f76300903e5bf32"
      },
      "name": "james1234",
      "password_expires_at": "2016-12-07T00:00:00.000000Z"
    }
  ]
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
    "message": "You are not authorized to perform the requested action: identity:xxxx",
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
