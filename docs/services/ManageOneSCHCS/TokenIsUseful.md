# TokenIsUseful

该接口用于校验指定Token的有效性，如果有效则返回Token的详细信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/auth/tokens`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Subject-Token
    required    string    header    待校验的token。该token和X-Auth-Token属于同一租户。
  --nocatalog
    optional    string    query    token中不显示catalog信息。
```

## 请求示例

```bash
hcloud ManageOneSCHCS TokenIsUseful --cli-profile=profileName --X-Subject-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "token": {
    "domain": {
      "id": "default",
      "name": "Default"
    },
    "expires_at": "2015-11-09T01:42:57.527363Z",
    "issued_at": "2015-11-09T00:42:57.527404Z",
    "methods": [
      "password"
    ],
    "roles": [
      {
        "id": "roleid1",
        "name": "role1"
      },
      {
        "id": "roleid2",
        "name": "role2"
      }
    ],
    "user": {
      "domain": {
        "id": "default",
        "name": "Default"
      },
      "id": "ee4dfb6e5540447cb3741905149d9b6e",
      "name": "admin"
    }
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
