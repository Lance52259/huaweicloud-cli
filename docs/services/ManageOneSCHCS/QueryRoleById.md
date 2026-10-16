# QueryRoleById

该接口提供查询权限详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/roles/{{role_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --role_id
    required    string    path    角色ID
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryRoleById --cli-profile=profileName --role_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "role": {
    "catalog": "BASE",
    "description": "Tenant Guest",
    "display_name": "Tenant Guest",
    "domain_id": null,
    "id": "19bb93eec4ca4f08aefdc02da76d8f3c",
    "links": {
      "self": "xxx/v3/roles/19bb93eec4ca4f08aefdc02da76d8f3c"
    },
    "name": "readonly",
    "policy": {
      "Statement": [
        {
          "Action": [
            "::Get",
            "::List"
          ],
          "Effect": "Allow"
        },
        {
          "Action": [
            "identity:*"
          ],
          "Effect": "Deny"
        }
      ],
      "Version": "1.0"
    },
    "type": "AA"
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
    "message": "You are not authorized to perform the requested action: identity:xxxx",
    "title": "Forbidden"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": {
    "code": 404,
    "message": "Could not find role: 2809756f748a46e2b92d58d309f67291",
    "title": "Not Found"
  }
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
