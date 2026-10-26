# CancelFlinkJob

取消Flink作业。此接口为异步接口，响应仅表示取消请求已接收，作业实际停止状态可通过[查询Flink作业状态](ShowFlinkJobState.xml)接口查询。
支持多种停止策略：
- NONE：立即停止不保存状态。
- STOP_WITH_SAVEPOINT：停止前创建快照。
- STOP_WITH_DRAIN：Drain模式停止，触发窗口计算后再创建快照停止。
- FORCE_CANCEL：强制取消，仅当作业已处于CANCELLING状态时可再次触发取消。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/cancel`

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
  --cancel_strategy
    required    string    body    **参数解释**：作业停止策略。
    **约束限制**：不涉及。
    **取值范围**：
      - NONE：立即停止，不保存状态。
      - STOP_WITH_SAVEPOINT：停止前创建快照。
      - STOP_WITH_DRAIN：Drain模式停止，先触发所有窗口计算并发送水位线，再创建快照停止。
      - FORCE_CANCEL：强制取消，仅当作业已处于CANCELLING状态时可再次触发取消。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake CancelFlinkJob --cli-profile=profileName --job_id=value --workspace_id=value --cancel_strategy=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
