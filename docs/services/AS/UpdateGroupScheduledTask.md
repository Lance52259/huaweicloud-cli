# UpdateGroupScheduledTask

更新计划任务

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`PUT /autoscaling-api/v1/{{project_id}}/scaling-groups/{{scaling_group_id}}/scheduled-tasks/{{scheduled_task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID
  --scheduled_task_id
    required    string    path    计划任务ID
  --instance_number.desire
    optional    integer    body    伸缩组期望实例数
  --instance_number.max
    optional    integer    body    伸缩组最大实例数
  --instance_number.min
    optional    integer    body    伸缩组最小实例数
  --name
    optional    string    body    计划任务名称
  --scheduled_policy.end_time
    optional    string    body    仅当recurrence_type不为空时生效且必选，表示计划任务的生效结束时间，格式为yyyy-MM-ddTHH:mmZ
  --scheduled_policy.launch_time
    optional    string    body    必选，执行时间，采用UTC时间，recurrence_type不填写或为空时，格式为yyyy-MM-ddTHH:mmZ, recurrence_type不为空时，格式为 HH:mm
  --scheduled_policy.recurrence_type
    optional    string    body    非必选，不填写时计划任务为定时执行， 填写时，为周期执行，且只能填写DAILY，WEEKLY，MONTHLY 中的一种，分别为按天，按周，按月周期执行
  --scheduled_policy.recurrence_value
    optional    string    body    仅当recurrence_type为WEEKLY，MONTHLY时必选，表示周期执行的具体日期，多个日期用,分割。recurrence_type为WEEKLY时，可填入1-7， recurrence_type为MONTHLY时，可填入1-31
  --scheduled_policy.start_time
    optional    string    body    非必选，仅当recurrence_type不为空时生效，表示计划任务的生效开始时间，格式为yyyy-MM-ddTHH:mmZ，不填写时默认为任务创建成功的时间
```

## 请求示例

1. 执行 `hcloud AS UpdateGroupScheduledTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS UpdateGroupScheduledTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_number": {
      "desire": 1,
      "max": 1,
      "min": 1
    },
    "name": "value",
    "scheduled_policy": {
      "end_time": "value",
      "launch_time": "value",
      "recurrence_type": "value",
      "recurrence_value": "value",
      "start_time": "value"
    }
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value",
    "scheduled_task_id": "value"
  }
}
```

```bash
hcloud AS UpdateGroupScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
