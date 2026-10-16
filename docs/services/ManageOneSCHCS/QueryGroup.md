# QueryGroup

该接口提供查询用户组信息的功能。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    query    用户组的名称，长度小于等于64字节。
  --domain_id
    optional    string    query    用户组所在Domain的ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryGroup --cli-profile=profileName --name=value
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
      "create_time": 1482566254983,
      "description": "",
      "domain_id": "ac7197fd67a24dc5850972854729a762",
      "id": "ff74abaeabe34c278a4b7693c7f0dff7",
      "links": {
        "self": "https://sample.domain.com/v3/groups/ff74abaeabe34c278a4b7693c7f0dff7"
      },
      "name": "group123"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://sample.domain.com/v3/groups?domain_id=ac7197fd67a24dc5850972854729a762\u0026name=group123"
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
