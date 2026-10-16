# CreateJobSchedule

创建数据库定时任务策略。每个类型最多只能创建100个自定义策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/db-job/schedules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --schedule_type
    required    string    body    策略类型，snapshot:快照策略, sync:同步策略。
  --daily_frequency.active_end_time
    optional    string    body    最后一次执行时间。每日执行多次时该参数必传，每日执行一次时不生效。 HH:mm:ss
  --daily_frequency.active_start_time
    optional    string    body    每日第一次执行时间。每日频率类型为每日一次时，则只执行这一次。 HH:mm:ss
  --daily_frequency.freq_interval_unit
    optional    string    body    执行间隔的单位。每日执行多次时该参数必传，每日执行一次时不生效。 second:秒, minute:分, hour:时
  --daily_frequency.freq_subday_interval
    optional    integer    body    执行间隔。每日执行多次时该参数必传，每日执行一次时不生效。取值范围1至99
  --daily_frequency.freq_subday_type
    optional    string    body    每日频率类型 once:每日一次, multiple:每日多次。
  --duration.active_end_date
    optional    string    body    最后一次执行日期。默认不会结束 yyyy-MM-dd
  --duration.active_start_date
    optional    string    body    第一次执行日期 yyyy-MM-dd。取值范围1990-01-01至2099-12-31
  --frequency.freq_interval
    optional    integer    body    执行间隔。取值范围1至99。
  --frequency.freq_interval_day_monthly
    optional    integer    body    频率类型为按月、每月按天时该参数必传，不为按月、每月按天时时不生效。
    每月执行的日期。取值范围1-31。
  --frequency.freq_interval_monthly
    optional    string    body    频率类型为按月、每月按周时该参数必传，不为按月、每月按周时时不生效。
    每周执行哪几天。 Sunday, Monday,Tuesday ... Saturday, day, weekday, weekend
  --frequency.freq_interval_weekly.[N]
    optional    array<string>    body    频率类型为按周时该参数必传，不为按周时不生效。
    每周执行哪几天。参数值：Monday，Tuesday … Sunday
  --frequency.freq_relative_interval_monthly
    optional    string    body    频率类型为按月、每月按周时该参数必传，不为按月、每月按周时时不生效。
    每月在哪周执行。 first, second, third, fourth, last
  --frequency.freq_type
    optional    string    body    策略频率类型 daily:按天, weekly:按周, monthly_day:按月、每月按天, monthly_week:按月、每月按周。
  --job_schedule_type
    optional    string    body    计划类型。默认值recurring。
    
    automatically：SQL Server代理启动时自动启动。
    cpu_idle：CPU空闲时启动。
    recurring：重复执行。
    one_time：执行一次。
  --one_time_occurrence.active_start_date
    optional    string    body    执行日期 yyyy-MM-dd。取值范围1990-01-01至2099-12-31
  --one_time_occurrence.active_start_time
    optional    string    body    执行时间。HH:mm:ss
```

## 请求示例

1. 执行 `hcloud RDS CreateJobSchedule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateJobSchedule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "daily_frequency": {
      "active_end_time": "value",
      "active_start_time": "value",
      "freq_interval_unit": "value",
      "freq_subday_interval": 1,
      "freq_subday_type": "value"
    },
    "duration": {
      "active_end_date": "value",
      "active_start_date": "value"
    },
    "frequency": {
      "freq_interval": 1,
      "freq_interval_day_monthly": 1,
      "freq_interval_monthly": "value",
      "freq_interval_weekly": [
        {}
      ],
      "freq_relative_interval_monthly": "value",
      "freq_type": "value"
    },
    "job_schedule_type": "value",
    "one_time_occurrence": {
      "active_start_date": "value",
      "active_start_time": "value"
    },
    "schedule_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateJobSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01"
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
