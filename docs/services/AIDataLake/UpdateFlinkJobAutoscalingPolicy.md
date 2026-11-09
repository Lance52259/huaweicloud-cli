# UpdateFlinkJobAutoscalingPolicy

热更新Flink作业自动调优配置。此接口为异步接口，作业运行中时配置将自动应用，无需重启作业。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`PUT /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/autoscaling-policy`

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
  --autoscaling_policy
    required    string    body    **参数解释**：自动调优配置，用于热更新Flink作业的自动调优配置。作业处于STARTING/RUNNING状态时，配置保存后立即下发生效；CREATED状态的作业在启动时生效；终态（CANCELLED/FAILED/FINISHED）作业仅保存配置。配置下发失败不会自动重试，可重新调用本接口重新下发。
    **约束限制**：不涉及。
  --autoscaling_policy.custom_config.{*}
    optional    string    body    **参数解释**：用户自定义的自动调优配置参数，为键值对形式，传入Flink Kubernetes Operator支持的job.autoscaler.*参数。最多支持50个参数，每个值长度为1~1024个字符。
    **约束限制**：采用全量替换模式，传入该字段时以本次传入内容为准；不传该字段时不修改自定义自动调优配置。参数名必须以job.autoscaler.开头。结构化字段同名键（job.autoscaler.enabled、job.autoscaler.vertex.max-parallelism、job.autoscaler.quota.cpu、job.autoscaler.quota.memory）配置不生效。
  --autoscaling_policy.enabled
    optional    boolean    body    **参数解释**：自动调优开关。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启自动调优。
      - false：关闭自动调优。
    **默认取值**：false。
  --autoscaling_policy.quota_cpu
    optional    integer    body    **参数解释**：CPU配额（单位：毫核）。
    **约束限制**：不涉及。
    **取值范围**：500~40000000。
    **默认取值**：16000。
  --autoscaling_policy.quota_memory
    optional    integer    body    **参数解释**：内存配额（单位：MB）。
    **约束限制**：不涉及。
    **取值范围**：2048~81920000。
    **默认取值**：65536。
  --autoscaling_policy.vertex_max_parallelism
    optional    integer    body    **参数解释**：算子最大并行度。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：1000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake UpdateFlinkJobAutoscalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake UpdateFlinkJobAutoscalingPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "autoscaling_policy": {
      "custom_config": {
        "job.autoscaler.target.catch-up.duration": "10 min",
        "job.autoscaler.target.utilization.max": "0.8",
        "job.autoscaler.target.utilization.min": "0.4",
        "{*}": "value"
      },
      "enabled": true,
      "quota_cpu": 4000,
      "quota_memory": 8192,
      "vertex_max_parallelism": 1000
    }
  },
  "path": {
    "job_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake UpdateFlinkJobAutoscalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
