# ShowOpsSubscriptionLtsInfo

查询租户关联的日志组日志流信息

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/agents/{{agent_id}}/subscription/lts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_id
    required    string    path    智能体id
```

## 请求示例

```bash
hcloud AgentArts ShowOpsSubscriptionLtsInfo --cli-profile=profileName --agent_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  log_group_id
    string    创建的日志组ID
  log_group_name
    string    创建的日志组名称
  log_stream_list.[N].log_stream_id
    string    创建的日志流ID
  log_stream_list.[N].log_stream_name
    string    创建的日志流名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_group_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
  "log_group_name": "test日志组",
  "log_stream_list": [
    {
      "log_stream_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
      "log_stream_name": "test日志流"
    }
  ]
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
