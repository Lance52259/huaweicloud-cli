# ShowOpsEvaluationQuota

该接口用于查询配额维度的免费配额和总配额信息。
适用场景：
- 查询评测任务或合成任务的免费配额使用情况。
- 查询指定配额维度的总配额限制和已用数量。
- 不传type参数时，返回所有7个配额维度的信息。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    optional    string    query    -
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].type
    string    **参数解释：**
    配额维度标识。取值范围：evaluation_task_count, parallel_online_evaluation_task_count, synthesis_task_count, parallel_synthesis_task_count, dataset_count, evaluator_count, label_count。
  [N].free_quota_limit
    integer    **参数解释：**
    免费配额上限。仅evaluation_task_count和synthesis_task_count有值，其他维度返回null。
  [N].free_used
    integer    **参数解释：**
    免费配额已用数量。仅evaluation_task_count和synthesis_task_count有值，其他维度返回null。
  [N].total_quota_limit
    integer    **参数解释：**
    总配额上限，从ServiceCM平台获取。
  [N].total_used_count
    integer    **参数解释：**
    总配额已用数量，统计未删除状态的数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "free_quota_limit": 0,
    "free_used": 0,
    "total_quota_limit": 0,
    "total_used_count": 0,
    "type": "string"
  }
]
```
### 错误响应示例（HTTP 400）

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
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 429）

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
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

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
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
