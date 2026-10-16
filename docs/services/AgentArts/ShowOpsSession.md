# ShowOpsSession

查询会话详情

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/sessions/{{session_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --session_id
    required    string    path    会话id
```

## 请求示例

```bash
hcloud AgentArts ShowOpsSession --cli-profile=profileName --session_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  session_id
    string    会话id
  latency
    number    耗时
  tokens
    number    tokens消耗
  input_tokens
    number    input tokens消耗
  output_tokens
    number    output tokens消耗
  trace_num
    number    trace数
  user_id
    string    用户id
  call_type
    string    模式
  start_time
    integer    时间戳
  domain_id
    string    租户domainId
  resource_id
    string    资源id
  resource_name
    string    资源名称
  resource_type
    string    资源类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "call_type": "debug",
  "domain_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
  "input_tokens": 1200,
  "latency": 10,
  "output_tokens": 1200,
  "resource_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
  "resource_name": "天气查询助手",
  "resource_type": "agent",
  "session_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
  "start_time": 1773104973000,
  "tokens": 1200,
  "trace_num": 10,
  "user_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66"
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
