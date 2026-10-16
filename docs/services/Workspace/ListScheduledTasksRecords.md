# ListScheduledTasksRecords

查询定时任务执行记录。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/scheduled-tasks/{{task_id}}/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。取值范围0-100，默认值是10。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
```

## 请求示例

```bash
hcloud Workspace ListScheduledTasksRecords --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks_records.[N].id
    string    任务执行记录id。
  tasks_records.[N].start_time
    string    执行时间，格式为yyyy-MM-dd HH:mm:ss。
  tasks_records.[N].task_type
    string    任务类型。START：开机，STOP：关机，REBOOT：重启，HIBERNATE：休眠，REBUILD：重建系统盘。
  tasks_records.[N].scheduled_type
    string    执行周期类型。FIXED_TIME：指定时间，DAY：按天，WEEK：按周，MONTH：按月。
  tasks_records.[N].life_cycle_type
    string    触发场景类型。
  tasks_records.[N].status
    string    本次执行状态。
  tasks_records.[N].success_num
    integer    成功桌面个数。
  tasks_records.[N].failed_num
    integer    失败桌面个数。
  tasks_records.[N].skip_num
    integer    跳过桌面个数。
  tasks_records.[N].time_zone
    string    时区。
  tasks_records.[N].execute_task_id
    string    执行定时任务的任务id，只有定时执行脚本返回。
  tasks_records.[N].execute_object_type
    string    执行定时任务的对象类型，只有定时执行脚本返回。
  tasks_records.[N].expire_time
    string    到期时间，格式为yyyy-MM-dd HH:mm:ss。
  tasks_records.[N].extra_params
    string    扩展参数，json格式。
  total_count
    integer    总个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks_records": [
    {
      "execute_object_type": "string",
      "execute_task_id": "string",
      "failed_num": 1,
      "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "scheduled_type": "FIXED_TIME",
      "skip_num": 1,
      "start_time": "2022-12-31 09:00:00",
      "status": "SUCCESS",
      "success_num": 1,
      "task_type": "START",
      "time_zone": "Asia/Shanghai"
    }
  ],
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
