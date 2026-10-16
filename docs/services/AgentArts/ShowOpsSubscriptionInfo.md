# ShowOpsSubscriptionInfo

查询租户关联的AOM APM LTS信息

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/subscription`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentArts ShowOpsSubscriptionInfo --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subscribe_apm_response.spec
    string    规格
  subscribe_apm_response.business_id
    string    应用id
  subscribe_apm_response.business_name
    string    名称
  subscribe_aom_response.prom_id
    string    普罗实例id
  subscribe_aom_response.prom_name
    string    普罗实例名称
  subscribe_aom_response.access_code
    string    aom访问码
  subscribe_aom_response.access_code_id
    string    aom访问码id
  subscribe_lts_response.log_group_id
    string    创建的日志组ID
  subscribe_lts_response.log_group_name
    string    创建的日志组名称
  subscribe_lts_response.log_stream_list.[N].log_stream_id
    string    创建的日志流ID
  subscribe_lts_response.log_stream_list.[N].log_stream_name
    string    创建的日志流名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subscribe_aom_response": {
    "access_code": "xxxxxxxxxx",
    "access_code_id": "xxxxxxxxxx",
    "prom_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
    "prom_name": "agent-ops-versatile-show"
  },
  "subscribe_apm_response": {
    "business_id": 1189597,
    "business_name": "normal",
    "spec": "normal"
  },
  "subscribe_lts_response": {
    "log_group_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
    "log_group_name": "test日志组",
    "log_stream_list": [
      {
        "log_stream_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
        "log_stream_name": "test日志流"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.05000001",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
