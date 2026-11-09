# BatchModifySubscription

批量修改订阅

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/replication/subscriptions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID。
  --subscription_ids.[N]
    required    array<string>    body    修改的订阅id列表。每次修改的订阅必须属于同一实例。
  --job_schedule.daily_frequency.active_end_time
    optional    string    body    最后一次执行时间。每日执行多次时该参数必传，每日执行一次时不生效。 HH:mm:ss
  --job_schedule.daily_frequency.active_start_time
    optional    string    body    每日第一次执行时间。每日频率类型为每日一次时，则只执行这一次。 HH:mm:ss
  --job_schedule.daily_frequency.freq_interval_unit
    optional    string    body    执行间隔的单位。每日执行多次时该参数必传，每日执行一次时不生效。 second:秒, minute:分, hour:时
  --job_schedule.daily_frequency.freq_subday_interval
    optional    integer    body    执行间隔。每日执行多次时该参数必传，每日执行一次时不生效。取值范围1至99
  --job_schedule.daily_frequency.freq_subday_type
    optional    string    body    每日频率类型 once:每日一次, multiple:每日多次。
  --job_schedule.duration.active_end_date
    optional    string    body    最后一次执行日期。默认不会结束 yyyy-MM-dd
  --job_schedule.duration.active_start_date
    optional    string    body    第一次执行日期 yyyy-MM-dd。取值范围1990-01-01至2099-12-31
  --job_schedule.frequency.freq_interval
    optional    integer    body    执行间隔。取值范围1至99。
  --job_schedule.frequency.freq_interval_day_monthly
    optional    integer    body    频率类型为按月、每月按天时该参数必传，不为按月、每月按天时时不生效。
    每月执行的日期。取值范围1-31。
  --job_schedule.frequency.freq_interval_monthly
    optional    string    body    频率类型为按月、每月按周时该参数必传，不为按月、每月按周时时不生效。
    每周执行哪几天。 Sunday, Monday,Tuesday ... Saturday, day, weekday, weekend
  --job_schedule.frequency.freq_interval_weekly.[N]
    optional    array<string>    body    频率类型为按周时该参数必传，不为按周时不生效。
    每周执行哪几天。参数值：Monday，Tuesday … Sunday
  --job_schedule.frequency.freq_relative_interval_monthly
    optional    string    body    频率类型为按月、每月按周时该参数必传，不为按月、每月按周时时不生效。
    每月在哪周执行。 first, second, third, fourth, last
  --job_schedule.frequency.freq_type
    optional    string    body    策略频率类型 daily:按天, weekly:按周, monthly_day:按月、每月按天, monthly_week:按月、每月按周。
  --job_schedule.id
    optional    string    body    策略id。
  --job_schedule.job_schedule_type
    optional    string    body    计划类型。默认值recurring。
    
    automatically：SQL Server代理启动时自动启动。
    cpu_idle：CPU空闲时启动。
    recurring：重复执行。
    one_time：执行一次。
  --job_schedule.one_time_occurrence.active_start_date
    optional    string    body    执行日期 yyyy-MM-dd。取值范围1990-01-01至2099-12-31
  --job_schedule.one_time_occurrence.active_start_time
    optional    string    body    执行时间。HH:mm:ss
  --job_schedule.schedule_type
    optional    string    body    策略类型。
  --job_schedule.user_defined
    optional    boolean    body    是否自定义策略。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS BatchModifySubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS BatchModifySubscription --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job_schedule": {
      "daily_frequency": {
        "active_end_time": "23:59:59",
        "active_start_time": "01:00:59",
        "freq_interval_unit": "minute",
        "freq_subday_interval": "10",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "2023-01-01"
      },
      "frequency": {
        "freq_interval": "5",
        "freq_interval_day_monthly": "31",
        "freq_interval_monthly": "weekday",
        "freq_interval_weekly": [
          {}
        ],
        "freq_relative_interval_monthly": "fourth",
        "freq_type": "daily"
      },
      "id": "7be09cc4-c269-4f3a-9539-aaf2b40d79a0",
      "job_schedule_type": "value",
      "one_time_occurrence": {
        "active_start_date": "2023-01-01",
        "active_start_time": "01:00:59"
      },
      "schedule_type": "sync",
      "user_defined": true
    },
    "subscription_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS BatchModifySubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subscriptions": [
    {
      "id": "a59096a6-143c-4478-bec6-92b6b516d138",
      "result": "success"
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
