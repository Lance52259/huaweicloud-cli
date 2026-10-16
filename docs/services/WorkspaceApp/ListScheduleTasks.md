# ListScheduleTasks

查询定时任务列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schedule-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --task_name
    optional    string    query    定时任务名称。
  --task_type
    optional    string    query    任务类型：
    * `RESTART_SERVER` - 定时重启服务器
    * `START_SERVER` - 定时开机
    * `STOP_SERVER` - 定时关机
    * `REINSTALL_OS` - 定时重装操作系统
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListScheduleTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListScheduleTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "task_name": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListScheduleTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    定时任务主键id。
  items.[N].task_name
    string    任务名称。
  items.[N].last_status
    string    job状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 完成
    * `FAILED` - 失败
  items.[N].task_type
    string    定时任务类型：
    * `RESTART_SERVER` - 定时重启服务器
    * `START_SERVER` - 定时开机
    * `STOP_SERVER` - 定时关机
    * `REINSTALL_OS` - 定时重装操作系统
  items.[N].task_cron
    string    定时任务表达式。
  items.[N].next_execution_time
    string    下一次执行时间。
  items.[N].schedule_task_policy.enforcement_enable
    boolean    当存在会话的时候，是否强制执行，强制执行开关。取值为：
    * false：表示关闭。
    * true：表示开启。
  items.[N].scheduled_type
    string    执行周期：
    * `FIXED_TIME` - 指定时间
    * `DAY` - 按天
    * `WEEK` - 按周
    * `MONTH` - 按月
  items.[N].day_interval
    integer    周期按天时：按x天间隔执行。
  items.[N].week_list
    string    周期按周时：取值1~7，英文逗号分隔，如1,2,7。
  items.[N].month_list
    string    周期按月时：取值1~12，英文逗号分隔，如1,3,12。
  items.[N].date_list
    string    周期按月时：取值1~31及L(代表当月最后一天)，英文逗号分隔，如1,2,28,L。
  items.[N].time_zone
    string    时区。
  items.[N].scheduled_date
    string    周期指定时间时：表示指定的日期，格式为yyyy-MM-dd。
  items.[N].scheduled_time
    string    指定的执行时间点，格式为HH:mm:ss。
  items.[N].expire_time
    string    到期时间。
  items.[N].description
    string    任务描述。
  items.[N].is_enable
    boolean    是否是开启状态。
  items.[N].create_time
    string    创建时间。
  items.[N].update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "create_time": "2022-03-07T10:40:43.858Z",
      "date_list": "1,2,28,L",
      "day_interval": 1,
      "description": "用于开关机。",
      "expire_time": "2022-03-07T10:40:43.858Z",
      "id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "is_enable": false,
      "last_status": "WAITING",
      "month_list": "1,3,12",
      "next_execution_time": "2022-12-23 09:00:00",
      "schedule_task_policy": {
        "enforcement_enable": false
      },
      "scheduled_date": "2022-12-23",
      "scheduled_time": "09:00:00",
      "scheduled_type": "day",
      "task_cron": "*/10 * * * * ?",
      "task_name": "定时开机任务",
      "task_type": "RESTART_SERVER",
      "time_zone": "Asia/Shanghai",
      "update_time": "2024-12-25T12:49:02.230Z",
      "week_list": "1,2,7"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
