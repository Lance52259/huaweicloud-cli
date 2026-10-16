# ListOpsAnalysisTaskFailureAffectedSessions

本接口用于查询某个分析任务下、某个具体问题的明细信息。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/analysis-tasks/{{analysis_task_id}}/failures/{{error_sub_category_name}}/sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --analysis_task_id
    required    string    path    **参数解释：**
    分析任务ID，标识任务的唯一标识符。获取方法请参考查询分析任务列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    32位ID字符串。
    
    **默认取值：**
    无
  --error_sub_category_name
    required    string    path    -
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAnalysisTaskFailureAffectedSessions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAnalysisTaskFailureAffectedSessions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "analysis_task_id": "value",
    "error_sub_category_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud AgentArts ListOpsAnalysisTaskFailureAffectedSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：** 满足过滤条件的记录总数，用于计算分页总页数。 **取值范围：** 不涉及
  sessions.[N].session_id
    string    **参数解释：**
    故障的session ID。
    
    **取值范围：**
    长度1-64个字符。
  sessions.[N].explanation
    string    **参数解释：**
    session故障的描述信息。
    
    **取值范围：**
    长度1-1024个字符。
  sessions.[N].failure_spans.[N].trace_id
    string    **参数解释：**
    故障的trace ID。
    
    **取值范围：**
    长度1-64个字符。
  sessions.[N].failure_spans.[N].span_id
    string    **参数解释：**
    故障的span ID。
    
    **取值范围：**
    长度1-64个字符。
  sessions.[N].failure_spans.[N].error_sub_category_name
    string    **参数解释：**
    故障类型。
    
    **取值范围：**
    长度1-128个字符。
  sessions.[N].failure_spans.[N].evidence
    string    **参数解释：**
    故障检测的证据。
    
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sessions": [
    {
      "explanation": "该 session 中多次出现工具未找到错误，导致流程中断",
      "failure_spans": [
        {
          "error_sub_category_name": "other",
          "evidence": "{\"reason\":\"tool_not_found\",\"tool\":\"search\"}",
          "span_id": "sp-001",
          "trace_id": "tr-abc123"
        }
      ],
      "session_id": "sess-001"
    },
    {
      "explanation": "该 session 调用工具超时",
      "failure_spans": [
        {
          "error_sub_category_name": "other",
          "evidence": "{\"reason\":\"tool_call_timeout\",\"tool\":\"calc\"}",
          "span_id": "sp-002",
          "trace_id": "tr-def456"
        }
      ],
      "session_id": "sess-002"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.07000101",
      "error_msg": "模型优化任务已存在"
    }
  ],
  "encoded_authorization_message": "encoded_authorization_message",
  "error_code": "AgentArts.07000403",
  "error_msg": "权限不足，拒绝访问"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
