# ListOpsAnalysisTaskInstances

本接口用于查询指定分析任务下的任务实例列表，支持通过任务状态进行过滤，并支持分页功能。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/analysis-tasks/{{analysis_task_id}}/task-instances`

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
  --status
    optional    string    query    **参数解释：**
    任务状态，用于根据状态筛选任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    scheduled: 待运行，running：运行中，skipped：跳过，success：成功完成，fail：运行失败，stopped：已停止。
    
    **默认取值：**
    无
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAnalysisTaskInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAnalysisTaskInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "analysis_task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsAnalysisTaskInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：** 满足过滤条件的记录总数，用于计算分页总页数。 **取值范围：** 0-100的整数。
  task_instances.[N].id
    string    **参数解释：**
    分析任务具体执行instance的ID。
    
    **取值范围：**
    UUID格式字符串。
  task_instances.[N].status
    string    **参数解释：**
    分析任务具体执行instance的状态。
    
    **取值范围：**
    scheduled: 待运行，running：运行中，skipped：跳过，success：成功完成，fail：运行失败，stopped：已停止。
  task_instances.[N].planned_start_time
    integer    **参数解释：**
    分析任务具体执行instance的计划执行时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  task_instances.[N].instance_start_time
    integer    **参数解释：**
    分析任务具体执行instance的实际开始执行时间，单位：毫秒（13位时间戳）。instance 尚未被认领执行时为 null。
    
    **取值范围：**
    13位毫秒级时间戳或 null。
  task_instances.[N].instance_end_time
    integer    **参数解释：**
    分析任务具体执行instance的实际完成时间，单位：毫秒（13位时间戳）。instance 尚未完成时为 null。
    
    **取值范围：**
    13位毫秒级时间戳或 null。
  task_instances.[N].data_start_time
    integer    **参数解释：**
    分析任务具体执行instance所分析的链路数据的起始时间，单位：毫秒（13位时间戳）。
    **取值范围：**
    13位毫秒级时间戳。
  task_instances.[N].data_end_time
    integer    **参数解释：**
    分析任务具体执行instance所分析的链路数据的截止时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  task_instances.[N].reason
    string    **参数解释：**
    instance失败或跳过的原因。success 时为 null。
    
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_instances": [
    {
      "data_end_time": 1744214400000,
      "data_start_time": 1744128000000,
      "id": "a1b2c3d4e5f6470080a1b2c3d4e5f647",
      "instance_end_time": 1744217100000,
      "instance_start_time": 1744214405000,
      "planned_start_time": 1744214400000,
      "reason": null,
      "status": "success"
    },
    {
      "data_end_time": 1744300800000,
      "data_start_time": 1744214400000,
      "id": "b2c3d4e5f6470080a1b2c3d4e5f647a",
      "instance_end_time": 1744303500000,
      "instance_start_time": 1744300805000,
      "planned_start_time": 1744300800000,
      "reason": "LLM 服务不可用",
      "status": "fail"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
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
