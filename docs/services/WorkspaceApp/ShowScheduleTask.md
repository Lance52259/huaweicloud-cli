# ShowScheduleTask

查询指定定时任务详情。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schedule-task/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    定时任务唯一标识。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowScheduleTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务id。
  task_type
    string    定时任务类型：
    * `RESTART_SERVER` - 定时重启服务器
    * `START_SERVER` - 定时开机
    * `STOP_SERVER` - 定时关机
    * `REINSTALL_OS` - 定时重装操作系统
  task_name
    string    任务名称。
  schedule_task_policy.enforcement_enable
    boolean    当存在会话的时候，是否强制执行，强制执行开关。取值为：
    * false：表示关闭。
    * true：表示开启。
  scheduled_type
    string    执行周期：
    * `FIXED_TIME` - 指定时间
    * `DAY` - 按天
    * `WEEK` - 按周
    * `MONTH` - 按月
  day_interval
    integer    周期按天时：按x天间隔执行。
  week_list
    string    周期按周时：取值1~7，英文逗号分隔，如1,2,7。
  month_list
    string    周期按月时：取值1~12，英文逗号分隔，如1,3,12。
  date_list
    string    周期按月时：取值1~31及L(代表当月最后一天)，英文逗号分隔，如1,2,28,L。
  time_zone
    string    时区。
  scheduled_date
    string    周期指定时间时：表示指定的日期，格式为yyyy-MM-dd。
  scheduled_time
    string    指定的执行时间点，格式为HH:mm:ss。
  expire_time
    string    到期时间，格式为。
  description
    string    描述。
  target_infos.[N].target_type
    string    定时任务对象类型：
    * `SERVER` - 服务器
    * `SERVER_GROUP` - 服务器组
  target_infos.[N].target_id
    string    对象id。
  target_infos.[N].target_name
    string    对象名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "date_list": "1,2,28,L",
  "day_interval": 1,
  "description": "一个描述。",
  "expire_time": "2022-03-07T10:40:43.858Z",
  "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
  "month_list": "1,3,12",
  "schedule_task_policy": {
    "enforcement_enable": false
  },
  "scheduled_date": "2022-12-23",
  "scheduled_time": "09:00:00",
  "scheduled_type": "day",
  "target_infos": [
    {
      "target_id": [
        "3f791197-d166-4c8e-81e4-38c40ffc1989"
      ],
      "target_name": "测试桌面",
      "target_type": "SERVER"
    }
  ],
  "task_name": "测试任务",
  "task_type": "RESTART_SERVER",
  "time_zone": "Asia/Shanghai",
  "week_list": "1,2,7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
