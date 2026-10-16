# CreateCoreSpaceApiKey

创建新的 API Key，用于数据面访问认证。
API Key 先于 Space 创建，创建后通过 CreateSpace 的 api_key_id 参数绑定到 Space。


- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/space-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentArts CreateCoreSpaceApiKey --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    **参数解释：**
    API Key ID，唯一标识一个 API Key，可通过"创建 API Key"接口获取。用于创建space时，指定入参api_key_id。
    **取值范围：**
    不涉及。
  api_key
    string    **参数解释：**
    API Key 明文（仅创建时返回一次，请妥善保存）。用于调用数据面API时的接口认证，请求头如下：Authorization: Bearer ${api_key}。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "api_key": "string",
  "id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
