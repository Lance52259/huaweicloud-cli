# ListGroupScheduledTasks

查询计划任务列表

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling-groups/{{scaling_group_id}}/scheduled-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID
  --limit
    optional    integer    query    查询的记录条数
  --marker
    optional    string    query    查询的分页marker
```

## 请求示例

```bash
hcloud AS ListGroupScheduledTasks --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    下一页的marker
  scheduled_tasks.[N].task_id
    string    计划任务ID
  scheduled_tasks.[N].scaling_group_id
    string    伸缩组ID
  scheduled_tasks.[N].name
    string    名称
  scheduled_tasks.[N].scheduled_policy.start_time
    string    非必选，仅当recurrence_type不为空时生效，表示计划任务的生效开始时间，格式为yyyy-MM-ddTHH:mmZ，不填写时默认为任务创建成功的时间
  scheduled_tasks.[N].scheduled_policy.end_time
    string    仅当recurrence_type不为空时生效且必选，表示计划任务的生效结束时间，格式为yyyy-MM-ddTHH:mmZ
  scheduled_tasks.[N].scheduled_policy.launch_time
    string    必选，执行时间，采用UTC时间，recurrence_type不填写或为空时，格式为yyyy-MM-ddTHH:mmZ, recurrence_type不为空时，格式为 HH:mm
  scheduled_tasks.[N].scheduled_policy.recurrence_type
    string    非必选，不填写时计划任务为定时执行， 填写时，为周期执行，且只能填写DAILY，WEEKLY，MONTHLY 中的一种，分别为按天，按周，按月周期执行
  scheduled_tasks.[N].scheduled_policy.recurrence_value
    string    仅当recurrence_type为WEEKLY，MONTHLY时必选，表示周期执行的具体日期，多个日期用,分割。recurrence_type为WEEKLY时，可填入1-7， recurrence_type为MONTHLY时，可填入1-31
  scheduled_tasks.[N].instance_number.max
    integer    伸缩组最大实例数
  scheduled_tasks.[N].instance_number.min
    integer    伸缩组最小实例数
  scheduled_tasks.[N].instance_number.desire
    integer    伸缩组期望实例数
  scheduled_tasks.[N].create_time
    string    创建时间
  scheduled_tasks.[N].tenant_id
    string    租户ID
  scheduled_tasks.[N].domain_id
    string    账号ID
  scheduled_tasks.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "next_marker": "xxxx"
  },
  "scheduled_tasks": [
    {
      "instance_number": {
        "max": 10
      },
      "name": "task_01",
      "scaling_group_id": "e5d27f5c-dd76-4a61-b4bc-a67c5686719a",
      "scheduled_policy": {
        "end_time": "2016-02-08T17:31Z",
        "launch_time": "16:00",
        "recurrence_type": "DAILY",
        "start_time": "2016-01-08T17:31Z"
      },
      "status": "INSERVICE",
      "task_id": "fd7d63ce-8f5c-443e-b9a0-bef9386b23b3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
