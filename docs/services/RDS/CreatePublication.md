# CreatePublication

创建发布

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/replication/publications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --is_create_snapshot_immediately
    required    boolean    body    是否立即创建快照。
  --job_schedule.id
    required    string    body    策略id。
  --publication_database
    required    string    body    发布数据库名。
  --publication_name
    required    string    body    发布名称。
    
    发布名称长度可在5～64个字符之间，由字母、数字或下划线组成，不能包含其他特殊字符。
  --tables.[N].table_name
    required    string    body    表名。
    
    表名长度可在1～64个字符之间，由字母、数字或下划线组成，不能包含其他特殊字符
  --extend_tables.[N]
    optional    array<string>    body    全选所有表后需要去除的表。
  --is_select_all_table
    optional    boolean    body    是否选择所有数据表。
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
  --subscription_options.allow_initialize_from_backup
    optional    boolean    body    允许使用备份文件初始化。
    
    true：允许。
    false：不允许。
  --subscription_options.independent_agent
    optional    boolean    body    独立的分发代理。
    
    true：使用。
    false：不使用。
  --subscription_options.replicate_ddl
    optional    boolean    body    复制架构更改。
    
    true：可更改。
    false：不可更改。
  --subscription_options.snapshot_always_available
    optional    boolean    body    快照始终可用。需要“独立的分发代理”。
    
    true：可用。
    false：不可用。
  --tables.[N].article_properties.delete_delivery_format
    optional    string    body    删除交付格式。
  --tables.[N].article_properties.delete_stored_procedure
    optional    string    body    删除存储过程。删除交付格式填(x)call_procedure时该项必填。
  --tables.[N].article_properties.destination_object_name
    optional    string    body    目标对象名称。
  --tables.[N].article_properties.destination_object_owner
    optional    string    body    目标对象命名空间。
  --tables.[N].article_properties.insert_delivery_format
    optional    string    body    插入交付格式。
  --tables.[N].article_properties.insert_stored_procedure
    optional    string    body    插入存储过程。插入交付格式填call_procedure时该项必填。
  --tables.[N].article_properties.update_delivery_format
    optional    string    body    更新交付格式。
  --tables.[N].article_properties.update_stored_procedure
    optional    string    body    更新存储过程。更新交付格式填(m/x/s)call_procedure时该项必填。
  --tables.[N].columns.[N]
    optional    array<string>    body    发布的字段（不传或为空说明选择所有字段）。
    
    字段名称长度可在1～64个字符之间，由字母、数字或下划线组成，不能包含其他特殊字符
  --tables.[N].filter.column
    optional    string    body    筛选字段（仅当筛选关系为空时生效，且筛选关系为空时必传）。
  --tables.[N].filter.condition
    optional    string    body    筛选条件（仅当筛选关系为空时生效，且筛选关系为空时必传）。
    取值范围： =, !=, >, <, >=, <=, LIKE, NOT LIKE, IN
  --tables.[N].filter.filters.[N].column
    optional    string    body    筛选字段（仅当筛选关系为空时生效，且筛选关系为空时必传）。
  --tables.[N].filter.filters.[N].condition
    optional    string    body    筛选条件（仅当筛选关系为空时生效，且筛选关系为空时必传）。
    取值范围： =, !=, >, <, >=, <=, LIKE, NOT LIKE, IN
  --tables.[N].filter.filters.[N].filters.[N]
    optional    array<object>    body    下级筛选器（仅当筛选关系不为空时生效，且筛选关系不为空时必传）。
  --tables.[N].filter.filters.[N].relation
    optional    string    body    筛选关系。 
    为空时表示当前为最下级筛选器，不为空时表示当前项还有下级筛选器
    不为空时取值范围：AND, OR
  --tables.[N].filter.filters.[N].value
    optional    string    body    筛选值（仅当筛选关系为空时生效，且筛选关系为空时必传）。
  --tables.[N].filter.relation
    optional    string    body    筛选关系。 
    为空时表示当前为最下级筛选器，不为空时表示当前项还有下级筛选器
    不为空时取值范围：AND, OR
  --tables.[N].filter.value
    optional    string    body    筛选值（仅当筛选关系为空时生效，且筛选关系为空时必传）。
  --tables.[N].filter_statement
    optional    string    body    筛选语句。不能包含英文单引号'。
  --tables.[N].primary_key.[N]
    optional    array<string>    body    主键。
  --tables.[N].schema
    optional    string    body    命名空间。默认值dbo。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS CreatePublication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreatePublication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "extend_tables": [
      {}
    ],
    "is_create_snapshot_immediately": true,
    "is_select_all_table": true,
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
    "publication_database": "DATABASE_NAME",
    "publication_name": "publication_name",
    "subscription_options": {
      "allow_initialize_from_backup": true,
      "independent_agent": true,
      "replicate_ddl": true,
      "snapshot_always_available": true
    },
    "tables": [
      {
        "article_properties": {
          "delete_delivery_format": "value",
          "delete_stored_procedure": "value",
          "destination_object_name": "DESTINATION_TABLE_TEST_1",
          "destination_object_owner": "dbo",
          "insert_delivery_format": "value",
          "insert_stored_procedure": "value",
          "update_delivery_format": "value",
          "update_stored_procedure": "value"
        },
        "columns": [
          {}
        ],
        "filter": {
          "column": "ID",
          "condition": "\u003e",
          "filters": [
            {
              "column": "ID",
              "condition": "\u003e",
              "filters": [
                {}
              ],
              "relation": "and",
              "value": "1"
            }
          ],
          "relation": "and",
          "value": "1"
        },
        "filter_statement": "WHERE [ID] \u003e 1",
        "primary_key": [
          {}
        ],
        "schema": "dbo",
        "table_name": "TABLE_TEST_1"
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
hcloud RDS CreatePublication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 202）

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
