# ListOpsEvolutionQuotas

获取当前认证账号的有效配额信息，包括配额类型、配额值和已使用数量。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evolution-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentArts ListOpsEvolutionQuotas --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].type
    string    **参数解释：**
    配额类型。
    **取值范围：**
    - model_tuning_task_count: 单个租户可以创建的模型优化任务个数
    - agent_tuning_task_count: 单个租户可以创建的智能体优化任务个数
    - parallel_agent_tuning_task_count: 单个租户可以并行运行的的智能体优化任务个数
    - analysis_task_count: 单个租户可以创建的分析任务个数
    - parallel_analysis_task_count: 单个租户可以并行运行的的分析任务个数
    - model_deployment_count: 单个租户可以创建的模型部署个数
  quotas.[N].quota
    integer    **参数解释：**
    当前配置的配额值。
    **取值范围：**
    取值为 1-10000个。
  quotas.[N].used
    integer    **参数解释：**
    已使用数量（实时计算）。
    **取值范围：**
    取值为 0-10000个。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota": 0,
      "type": "model_tuning_task_count,agent_tuning_task_count,parallel_agent_tuning_task_count,analysis_task_count,parallel_analysis_task_count,model_deployment_count",
      "used": 0
    }
  ]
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
