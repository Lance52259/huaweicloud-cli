# ShowDisasterProgress

该接口用于查询容灾进度详情信息操作。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/disaster-recovery/{{disaster_recovery_id}}/show-progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery_id
    required    string    path    **参数解释**：
    容灾ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowDisasterProgress --cli-profile=profileName --project_id=value --disaster_recovery_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery_progress.primary_cluster.key
    string    **参数解释**：
    本次备份恢复ID。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.primary_cluster.action_type
    string    **参数解释**：
    - Backup，备份。
    - Restore，恢复。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.primary_cluster.unrestore_keys
    string    **参数解释**：
    待恢复的备份集ID。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.primary_cluster.action_start_time
    string    **参数解释**：
    当前动作开始时间。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.primary_cluster.action_end_time
    string    **参数解释**：
    当前动作结束时间。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.standby_cluster.key
    string    **参数解释**：
    本次备份恢复ID。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.standby_cluster.action_type
    string    **参数解释**：
    - Backup，备份。
    - Restore，恢复。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.standby_cluster.unrestore_keys
    string    **参数解释**：
    待恢复的备份集ID。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.standby_cluster.action_start_time
    string    **参数解释**：
    当前动作开始时间。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.standby_cluster.action_end_time
    string    **参数解释**：
    当前动作结束时间。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.latest_barrier_time
    string    **参数解释**：
    故障发生时间。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.last_recovery_spend
    integer    **参数解释**：
    上一个备份集恢复消耗时间，单位：秒（s）。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.recovery_point_object
    integer    **参数解释**：
    数据恢复目标时间，单位：秒（s）。
    **取值范围**：
    不涉及。
  disaster_recovery_progress.recovery_time_object
    integer    **参数解释**：
    服务恢复目标时间，单位：秒（s）。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery_progress": {
    "last_recovery_spend": 30,
    "latest_barrier_time": "2023-03-28 10:24:40",
    "primary_cluster": {
      "action_end_time": "2023-03-27 20:17:00",
      "action_start_time": "2023-03-27 20:16:34",
      "action_type": "Backup",
      "key": 20230327201637,
      "unrestore_keys": "N/A"
    },
    "recovery_point_object": 50886,
    "recovery_time_object": 600,
    "standby_cluster": {
      "action_end_time": "2023-03-27 20:24:40",
      "action_start_time": "2023-03-27 20:18:27",
      "action_type": "Restore",
      "key": 20230327201637,
      "unrestore_keys": "N/A"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
