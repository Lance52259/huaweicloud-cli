# ShowOpsAgentMetric

查询时间范围内智能体的总数 草稿数 发布态数

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/agents/metric`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    required    integer    query    时间戳
  --start_time
    required    integer    query    时间戳
```

## 请求示例

```bash
hcloud AgentArts ShowOpsAgentMetric --cli-profile=profileName --end_time=1 --start_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_agent_list.[N].metric_name
    string    指标名
  metric_agent_list.[N].total
    integer    总数
  metric_agent_list.[N].draft_total
    integer    草稿类型的总数
  metric_agent_list.[N].release_total
    integer    已发布版本总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metric_agent_list": [
    {
      "draft_total": 20,
      "metric_name": "agent",
      "release_total": 20,
      "total": 20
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
