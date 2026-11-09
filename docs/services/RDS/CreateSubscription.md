# CreateSubscription

创建订阅

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/replication/subscriptions`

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
    required    string    path    实例ID
  --subscriptions.[N].initialize_at
    required    string    body    初始化类型：不初始化(do_not)、立即初始化(immediate)、首次同步初始化(at_first_sync)。
  --subscriptions.[N].subscription_database
    required    string    body    订阅数据库名。
  --subscriptions.[N].subscription_type
    required    string    body    订阅方式，push:推送。
  --current_publication_id
    optional    string    body    给发布创建订阅时的发布id。给发布创建订阅时必传，不传时则为创建本地订阅。
  --subscriptions.[N].bak_bucket_name
    optional    string    body    备份文件所在的obs桶名。
    若bak_file_name为空，该参数无效。
    若该值为空，则备份文件来源为rds的备份文件。
    若该值不为空，则备份文件来源为用户obs桶。
  --subscriptions.[N].bak_file_name
    optional    string    body    备份文件名称。若该值不为空，则订阅初始化方式为通过备份文件初始化。
  --subscriptions.[N].independent_agent
    optional    boolean    body    独立的分发代理。
    
    true：使用。
    false：不使用。
  --subscriptions.[N].initialize_info.backup_id
    optional    string    body    使用备份文件初始化的备份文件ID。
  --subscriptions.[N].initialize_info.bucket_name
    optional    string    body    使用OBS内备份文件恢复的bucket名称。
  --subscriptions.[N].initialize_info.file_name
    optional    string    body    OBS桶内备份文件的名称。
  --subscriptions.[N].initialize_info.file_path
    optional    string    body    OBS桶内备份文件的路径。
  --subscriptions.[N].initialize_info.file_source
    optional    string    body    初始化使用的文件源，仅支持OBS或BACKUP。
  --subscriptions.[N].initialize_info.overwrite_restore
    optional    boolean    body    是否使用备份文件对订阅库进行覆盖还原。
  --subscriptions.[N].job_schedule.daily_frequency.active_end_time
    optional    string    body    最后一次执行时间。每日执行多次时该参数必传，每日执行一次时不生效。 HH:mm:ss
  --subscriptions.[N].job_schedule.daily_frequency.active_start_time
    optional    string    body    每日第一次执行时间。每日频率类型为每日一次时，则只执行这一次。 HH:mm:ss
  --subscriptions.[N].job_schedule.daily_frequency.freq_interval_unit
    optional    string    body    执行间隔的单位。每日执行多次时该参数必传，每日执行一次时不生效。 second:秒, minute:分, hour:时
  --subscriptions.[N].job_schedule.daily_frequency.freq_subday_interval
    optional    integer    body    执行间隔。每日执行多次时该参数必传，每日执行一次时不生效。取值范围1至99
  --subscriptions.[N].job_schedule.daily_frequency.freq_subday_type
    optional    string    body    每日频率类型 once:每日一次, multiple:每日多次。
  --subscriptions.[N].job_schedule.duration.active_end_date
    optional    string    body    最后一次执行日期。默认不会结束 yyyy-MM-dd
  --subscriptions.[N].job_schedule.duration.active_start_date
    optional    string    body    第一次执行日期 yyyy-MM-dd。取值范围1990-01-01至2099-12-31
  --subscriptions.[N].job_schedule.frequency.freq_interval
    optional    integer    body    执行间隔。取值范围1至99。
  --subscriptions.[N].job_schedule.frequency.freq_interval_day_monthly
    optional    integer    body    频率类型为按月、每月按天时该参数必传，不为按月、每月按天时时不生效。
    每月执行的日期。取值范围1-31。
  --subscriptions.[N].job_schedule.frequency.freq_interval_monthly
    optional    string    body    频率类型为按月、每月按周时该参数必传，不为按月、每月按周时时不生效。
    每周执行哪几天。 Sunday, Monday,Tuesday ... Saturday, day, weekday, weekend
  --subscriptions.[N].job_schedule.frequency.freq_interval_weekly.[N]
    optional    array<string>    body    频率类型为按周时该参数必传，不为按周时不生效。
    每周执行哪几天。参数值：Monday，Tuesday … Sunday
  --subscriptions.[N].job_schedule.frequency.freq_relative_interval_monthly
    optional    string    body    频率类型为按月、每月按周时该参数必传，不为按月、每月按周时时不生效。
    每月在哪周执行。 first, second, third, fourth, last
  --subscriptions.[N].job_schedule.frequency.freq_type
    optional    string    body    策略频率类型 daily:按天, weekly:按周, monthly_day:按月、每月按天, monthly_week:按月、每月按周。
  --subscriptions.[N].job_schedule.id
    optional    string    body    策略id。
  --subscriptions.[N].job_schedule.job_schedule_type
    optional    string    body    计划类型。默认值recurring。
    
    automatically：SQL Server代理启动时自动启动。
    cpu_idle：CPU空闲时启动。
    recurring：重复执行。
    one_time：执行一次。
  --subscriptions.[N].job_schedule.one_time_occurrence.active_start_date
    optional    string    body    执行日期 yyyy-MM-dd。取值范围1990-01-01至2099-12-31
  --subscriptions.[N].job_schedule.one_time_occurrence.active_start_time
    optional    string    body    执行时间。HH:mm:ss
  --subscriptions.[N].local_subscription.publication_id
    optional    string    body    直接创建订阅时，服务器来源为云上实例的发布id。
  --subscriptions.[N].local_subscription.publication_name
    optional    string    body    直接创建订阅时，服务器来源为云上实例的发布名称。
  --subscriptions.[N].publication_subscription.subscription_instance_id
    optional    string    body    订阅服务器来源为云上实例时的订阅实例id。
  --subscriptions.[N].publication_subscription.user_info.login_user_name
    optional    string    body    登录名。
  --subscriptions.[N].publication_subscription.user_info.login_user_password
    optional    string    body    登录密码。要求密码长度在5~64位之间。
  --subscriptions.[N].publication_subscription.user_info.server_ip
    optional    string    body    服务器ip。
  --subscriptions.[N].publication_subscription.user_info.server_name
    optional    string    body    服务器名称。
  --subscriptions.[N].publication_subscription.user_info.server_port
    optional    integer    body    端口号。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS CreateSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateSubscription --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "current_publication_id": "value",
    "subscriptions": [
      {
        "bak_bucket_name": "value",
        "bak_file_name": "value",
        "independent_agent": true,
        "initialize_at": "value",
        "initialize_info": {
          "backup_id": "value",
          "bucket_name": "value",
          "file_name": "value",
          "file_path": "value",
          "file_source": "value",
          "overwrite_restore": true
        },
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
          }
        },
        "local_subscription": {
          "publication_id": "value",
          "publication_name": "value"
        },
        "publication_subscription": {
          "subscription_instance_id": "value",
          "user_info": {
            "login_user_name": "rdsuser",
            "login_user_password": "password",
            "server_ip": "192.168.0.1",
            "server_name": "MSSQL-DAF72D40\\MSSQL2017STD",
            "server_port": "1433"
          }
        },
        "subscription_database": "value",
        "subscription_type": "value"
      }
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
hcloud RDS CreateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "7be09cc4-c269-4f3a-9539-aaf2b40d79a0"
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
