# QueryGroupInfo

该接口提供查询用户组详细信息的功能。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/groups/{{group_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组的ID。
  --name
    required    string    query    用户组的名称。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryGroupInfo --cli-profile=profileName --group_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "create_time": 1494943784468,
    "description": "Contract developers",
    "domain_id": "d54061ebcb5145dd814f8eb3fe9b7ac0",
    "id": "ab9f261180d746ef8624beb5ae39b5aa",
    "links": {
      "self": "https://sample.domain.com/v3/groups/ab9f261180d746ef8624beb5ae39b5aa"
    },
    "name": "abcdef"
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
    "message": "Could not find group: 2809756f748a46e2b92d58d309f67291",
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
