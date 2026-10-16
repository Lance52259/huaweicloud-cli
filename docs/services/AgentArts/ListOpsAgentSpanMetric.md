# ListOpsAgentSpanMetric

查询调用链span指标

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/agent/{{agent_id}}/span/{{span_name}}/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_id
    required    string    path    agentId
  --span_name
    required    string    path    spanName
  --span_time
    required    string    query    -
```

## 请求示例

```bash
hcloud AgentArts ListOpsAgentSpanMetric --cli-profile=profileName --agent_id=value --span_name=value --span_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent_span_metric_list.[N].metric_name
    string    指标名称
  agent_span_metric_list.[N].metric_total_value
    integer    总数
  agent_span_metric_list.[N].agent_metric_value_list.[N].time
    integer    时间戳
  agent_span_metric_list.[N].agent_metric_value_list.[N].value
    string    某个点的具体值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_span_metric_list": [
    {
      "agent_metric_value_list": [
        {
          "time": 1754364381000,
          "value": 20
        }
      ],
      "metric_name": "string",
      "metric_total_value": 0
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
