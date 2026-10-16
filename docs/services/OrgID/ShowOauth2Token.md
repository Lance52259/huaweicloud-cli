# ShowOauth2Token

用户级Token获取

- 云服务：OrgID（OrgID）
- 接口版本：v1
- 请求方式：`POST /orgid/openapi/v1/oauth2/token`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --client_id
    required    string    formData    客户端应用注册ID
  --client_secret
    required    string    formData    客户端应用注册密钥
  --code
    required    string    formData    授权码
  --grant_type
    required    string    formData    固定值authorization_code
  --redirect_uri
    required    string    formData    重定向地址，与授权码重定向地址一直，与应用注册是配置的回调地址校验需要一致
  --access_type
    optional    string    formData    接入模式，默认在线模式，可不填，值为离线模式时，设置为offline会返回refresh_token
```

## 请求示例

1. 执行 `hcloud OrgID ShowOauth2Token --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OrgID ShowOauth2Token --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "access_type": "value",
    "client_id": "value",
    "client_secret": "value",
    "code": "value",
    "grant_type": "value",
    "redirect_uri": "value"
  }
}
```

```bash
hcloud OrgID ShowOauth2Token --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_token
    string    用户级接入token
  refresh_token
    string    用户级刷新token，离线模式适用，用于服务端主动刷新用户token
  scope
    string    授权信息范围
  token_type
    string    token类型，固定值“Bearer”，消息头传入token时前缀填入方式
  expires_in
    integer    token失效时长
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_token": "string",
  "expires_in": 0,
  "refresh_token": "string",
  "scope": "string",
  "token_type": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string",
  "error_code": "string",
  "error_description": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string",
  "error_code": "string",
  "error_description": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string",
  "error_code": "string",
  "error_description": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
