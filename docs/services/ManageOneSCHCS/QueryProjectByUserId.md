# QueryProjectByUserId

该接口用于查询指定用户可访问的项目信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/users/{{user_id}}/projects`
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
hcloud ManageOneSCHCS QueryProjectByUserId --cli-profile=profileName --user_id=value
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
    "self": "www.example.com/v3/auth/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "398998b5392f4150ad48fe456d6de4f1",
      "enabled": true,
      "id": "9041929bcc6e4bfe85add4e7b96ffdd7",
      "is_domain": false,
      "links": {
        "self": "www.example.com/v3/projects/9041929bcc6e4bfe85add4e7b96ffdd7"
      },
      "name": "region_name",
      "parent_id": "398998b5392f4150ad48fe456d6de4f1"
    },
    {
      "description": "",
      "domain_id": "398998b5392f4150ad48fe456d6de4f1",
      "enabled": true,
      "id": "ee65ca70d3cf43aaa1ea6492ce15f289",
      "is_domain": false,
      "links": {
        "self": "www.example.com/v3/projects/ee65ca70d3cf43aaa1ea6492ce15f289"
      },
      "name": "MOS",
      "parent_id": "398998b5392f4150ad48fe456d6de4f1"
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
