# UpdateScheduleTask

修改定时任务。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/schedule-task/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    定时任务唯一标识。
  --date_list
    optional    string    body    周期按月时：取值1~31及L(代表当月最后一天)，英文逗号分隔，如1,2,28,L。
  --day_interval
    optional    integer    body    周期按天时：按x天间隔执行。
  --description
    optional    string    body    任务描述。
  --expire_time
    optional    string    body    到期时间。
  --is_enable
    optional    boolean    body    是否启用：
    'true': 启用
    'false': 禁用
  --month_list
    optional    string    body    周期按月时：取值1~12，英文逗号分隔，如1,3,12。
  --schedule_task_policy.enforcement_enable
    optional    boolean    body    当存在会话的时候，是否强制执行，强制执行开关。取值为：
    * false：表示关闭。
    * true：表示开启。
  --scheduled_date
    optional    string    body    周期指定时间时：表示指定的日期，格式为yyyy-MM-dd。
  --scheduled_time
    optional    string    body    指定的执行时间点，格式为HH:mm:ss。
  --scheduled_type
    optional    string    body    执行周期类型，可选值为：
    - FIXED_TIME：指定时间。
    - DAY：按天。
    - WEEK：按周。
    - MONTH：按月。
  --scheduled_type
    optional    string    body    执行周期：
    * `FIXED_TIME` - 指定时间
    * `DAY` - 按天
    * `WEEK` - 按周
    * `MONTH` - 按月
  --target_infos.[N].target_id
    optional    string    body    对象id。
  --target_infos.[N].target_name
    optional    string    body    对象名称。
  --target_infos.[N].target_type
    optional    string    body    定时任务对象类型：
    * `SERVER` - 服务器
    * `SERVER_GROUP` - 服务器组
  --task_name
    optional    string    body    任务名称，名称需满足如下规则:
    1. 由中文，英文大小写，数字，_-组成，不能有空格
    2. 长度范围1~64个字符
  --task_type
    optional    string    body    定时任务类型：
    * `RESTART_SERVER` - 定时重启服务器
    * `START_SERVER` - 定时开机
    * `STOP_SERVER` - 定时关机
    * `REINSTALL_OS` - 定时重装操作系统
  --time_zone
    optional    string    body    时区。
  --week_list
    optional    string    body    周期按周时：取值1~7，英文逗号分隔，如1,2,7。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp UpdateScheduleTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UpdateScheduleTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "date_list": "1,2,28,L",
    "day_interval": 1,
    "description": "用于开关机",
    "expire_time": "2022-03-07T10:40:43.858Z",
    "is_enable": true,
    "month_list": "1,3,12",
    "schedule_task_policy": {
      "enforcement_enable": false
    },
    "scheduled_date": "2022-12-23",
    "scheduled_time": "09:00:00",
    "scheduled_type": "day",
    "target_infos": [
      {
        "target_id": "",
        "target_name": "测试桌面",
        "target_type": "SERVER"
      }
    ],
    "task_name": "定时开机任务",
    "task_type": "RESTART_SERVER",
    "time_zone": "Asia/Shanghai",
    "week_list": "1,2,7"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp UpdateScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    定时任务主键id。
  task_name
    string    任务名称。
  last_status
    string    job状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 完成
    * `FAILED` - 失败
  task_type
    string    定时任务类型：
    * `RESTART_SERVER` - 定时重启服务器
    * `START_SERVER` - 定时开机
    * `STOP_SERVER` - 定时关机
    * `REINSTALL_OS` - 定时重装操作系统
  task_cron
    string    定时任务表达式。
  next_execution_time
    string    下一次执行时间。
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
    string    到期时间。
  description
    string    任务描述。
  is_enable
    boolean    是否是开启状态。
  create_time
    string    创建时间。
  update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
  "update_time": "2024-12-25T12:38:27.942Z",
  "week_list": "1,2,7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
