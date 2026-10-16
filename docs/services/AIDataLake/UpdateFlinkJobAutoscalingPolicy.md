# UpdateFlinkJobAutoscalingPolicy

热更新Flink作业自动调优配置。此接口为异步接口，作业运行中时配置将自动应用，无需重启作业。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`PUT /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/autoscaling-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    **参数解释**：Flink作业ID，用于唯一标识一个Flink作业，可通过[查询Flink作业列表](ListFlinkJobs.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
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

1. 执行 `hcloud AIDataLake UpdateFlinkJobAutoscalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake UpdateFlinkJobAutoscalingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "autoscaling_policy": {
      "custom_config": {
        "{*}": "value"
      },
      "enabled": true,
      "quota_cpu": 1,
      "quota_memory": 1,
      "vertex_max_parallelism": 1
    }
  },
  "path": {
    "job_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake UpdateFlinkJobAutoscalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
