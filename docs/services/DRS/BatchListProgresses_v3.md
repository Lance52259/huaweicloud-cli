# BatchListProgresses

根据任务ID批量查询全量进度、增量时延信息。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --jobs.[N]
    required    array<string>    body    **参数解释**：
    
    批量查询任务ID列表，通过该参数指定需要查询进度的一个或多个任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS BatchListProgresses/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchListProgresses/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchListProgresses/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    
    返回的任务进度信息总数，表示本次查询成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].job_id
    string    **参数解释**：
    
    迁移任务ID，用于唯一标识一个数据复制任务，在查询、修改、删除等操作中作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].progress
    string    **参数解释**：
    
    迁移百分比，表示当前任务的数据迁移完成进度。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0-100。
    
    **默认取值**：
    
    不涉及
  results.[N].incre_trans_delay
    string    **参数解释**：
    
    增量迁移时延。当任务处于增量阶段时，该值表示源库与目标库之间的数据同步延迟。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].incre_trans_delay_millis
    string    **参数解释**：
    
    增量迁移时延，与incre_trans_delay含义相同，但以毫秒为单位提供更精确的时延信息。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].task_mode
    string    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    单主灾备场景仅支持选择FULL_INCR_TRANS（全量+增量）。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据，迁移完成后任务结束
    - INCR_TRANS：增量迁移，仅同步新增数据变更，适用于持续同步场景
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量，适用于平滑切换场景
    
    **默认取值**：
    
    不涉及
  results.[N].transfer_status
    string    **参数解释**：
    
    任务当前传输状态，表示数据迁移任务所处的运行阶段，可用于判断任务是否正常推进。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATING：创建中
    - CREATE_FAILED：创建失败
    - CONFIGURATION：配置中
    - WAITING_FOR_START：等待启动中
    - RELEASE_RESOURCE_COMPLETE：已结束
    - DELETED：已删除
    - INCRE_TRANSFER_STARTED：增量迁移中
    - INCRE_TRANSFER_FAILED：增量迁移失败
    - FULL_TRANSFER_STARTED：全量迁移中
    - FULL_TRANSFER_COMPLETE：全量迁移完成
    - PAUSING：暂停中
    - FULL_TRANSFER_FAILED：全量迁移失败
    
    **默认取值**：
    
    不涉及
  results.[N].process_time
    string    **参数解释**：
    
    迁移时间，格式为毫秒级Unix时间戳，表示任务最近一次进度更新时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].remaining_time
    string    **参数解释**：
    
    预计剩余完成时间，单位为秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].progress_map.{*}.completed
    string    **参数解释**：
    
    完成进度，以百分比形式表示，如"94%"、"100%"。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].progress_map.{*}.remaining_time
    string    **参数解释**：
    
    该子项迁移的预计剩余时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务报错时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].apply_rows_rate
    integer    **参数解释**：
    
    增量迁移RPS。
    
    **约束限制**：
    
    值为-1时代表任务尚未进入到增量状态。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].apply_bytes_rate
    integer    **参数解释**：
    
    增量迁移网络流量。
    
    **约束限制**：
    
    值为-1时代表任务尚未进入到增量状态。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "apply_bytes_rate": 0,
      "apply_rows_rate": 0,
      "incre_trans_delay": "0",
      "job_id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "process_time": "1608274919000",
      "progress": "100",
      "remaining_time": "0",
      "task_mode": "FULL_INCR_TRANS",
      "transfer_status": "INCRE_TRANSFER_STARTED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
