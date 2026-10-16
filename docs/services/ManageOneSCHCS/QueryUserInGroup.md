# QueryUserInGroup

该接口用于查询指定用户所属的用户组信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/users/{{user_id}}/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryUserInGroup --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "create_time": 1472888495993,
      "description": "User group that has the permission for all system operations",
      "domain_id": "88b16b6440684467b8825d7d96e154d8",
      "id": "e21c7a1e415c4604927948dc24750716",
      "links": {
        "self": "https://sample.domain.com/v3/groups/e21c7a1e415c4604927948dc24750716"
      },
      "name": "admin"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://sample.domain.com/v3/users/f7cb4876e5174c0885433e280e831c43/groups"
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
    "title": "You are not authorized to perform the requested action."
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": {
    "code": 404,
    "message": "Could not find user: 2809756f748a46e2b92d58d309f67291",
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
