# ShowFlinkJobAutoscalingPolicy

查询Flink作业当前的自动调优配置。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/autoscaling-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：Flink作业ID，用于唯一标识一个Flink作业，可通过[查询Flink作业列表](ListFlinkJobs.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowFlinkJobAutoscalingPolicy --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  autoscaling_policy
    string    **参数解释**：自动调优配置。
    **约束限制**：不涉及。
  autoscaling_policy.enabled
    boolean    **参数解释**：自动调优开关。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启自动调优。
      - false：关闭自动调优。
    **默认取值**：false。
  autoscaling_policy.vertex_max_parallelism
    integer    **参数解释**：算子最大并行度。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：1000。
  autoscaling_policy.quota_cpu
    integer    **参数解释**：CPU配额（单位：毫核）。
    **约束限制**：不涉及。
    **取值范围**：500~40000000。
    **默认取值**：16000。
  autoscaling_policy.quota_memory
    integer    **参数解释**：内存配额（单位：MB）。
    **约束限制**：不涉及。
    **取值范围**：2048~81920000。
    **默认取值**：65536。
  autoscaling_policy.custom_config.{*}
    string    **参数解释**：用户自定义的自动调优配置参数，为键值对形式，传入Flink Kubernetes Operator支持的job.autoscaler.*参数。最多支持50个参数，每个值长度为1~1024个字符。
    **约束限制**：采用全量替换模式。以传入内容覆盖旧内容；不传该字段则保留现有配置不变。参数名必须以job.autoscaler.开头。结构化字段同名键（job.autoscaler.enabled、job.autoscaler.vertex.max-parallelism、job.autoscaler.quota.cpu、job.autoscaler.quota.memory）配置不生效。
  autoscaling_policy.sync_status
    string    **参数解释**：自动调优配置的同步状态。配置下发失败时置为FAILED，可通过重新调用更新接口重新下发。
    **约束限制**：不涉及。
    **取值范围**：
      - PENDING：配置已保存，尚未确认下发。
      - SYNCED：配置已确认下发成功。
      - FAILED：配置下发失败，需重新下发。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "autoscaling_policy": {
    "custom_config": {
      "job.autoscaler.target.catch-up.duration": "10 min",
      "job.autoscaler.target.utilization.max": "0.8"
    },
    "enabled": true,
    "quota_cpu": 4000,
    "quota_memory": 8192,
    "sync_status": "SYNCED",
    "vertex_max_parallelism": 1000
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter",
  "solution_msg": "Please check the input parameters according to the documentation."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.01051001",
  "error_msg": "Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 does not exist",
  "solution_msg": "Please check if Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 is entered correctly or has been deleted."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
