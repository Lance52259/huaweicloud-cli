# GetPersonalAgency

该接口用来获取指定委托的详细信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3.0/OS-AGENCY/agencies/{{agency_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_id
    required    string    path    委托的ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS GetPersonalAgency --cli-profile=profileName --agency_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency": {
    "create_time": "2017-01-06T05:56:09.738212",
    "description": " testsfdas ",
    "domain_id": "0ae9c6993a2e47bb8c4c7a9bb8278d61",
    "duration": null,
    "expire_time": null,
    "id": "c1a06ec7387f430c8122d6f336c66dcf",
    "name": "exampleagency",
    "trust_domain_id": "3ebe1024db46485cb02ef08d3c348477"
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
    "message": "Could not find agency: 2809756f748a46e2b92d58d309f67291",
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
