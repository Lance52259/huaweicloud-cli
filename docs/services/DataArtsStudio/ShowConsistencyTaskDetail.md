# ShowConsistencyTaskDetail

获取对账作业详情。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/consistency-tasks/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --id
    required    string    path    对账作业ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowConsistencyTaskDetail --cli-profile=profileName --project_id=value --workspace=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    ID
  name
    string    作业名称
  description
    string    作业描述
  category_id
    integer    所属目录ID
  level
    string    SUGGEST:提示, MINOR:一般, MAJOR:严重, FATAL:致命
  alarm_condition
    string    统一告警条件
  alarm_notify
    boolean    是否开启通知告警
  alarm_notify_type
    string    TRIGGER_ALARM:触发告警, RUN_SUCCESS:运行成功, TRIGGER_ALARM_AND_RUNNING_SUCCESS:触发告警和运行成功
  alarm_notify_topic
    string    通知主题名
  schedule_type
    string    调度类型，ONCE：单次调度，PERIODIC：周期性调度
  schedule_period
    string    调度周期，MINUTE:按分钟调度，HOUR:按小时调度，DAY:按天调度，WEEK:按周调度
  schedule_interval
    string    调度间隔，注意：当调度周期为分钟、小时、天时，间隔时间为数字；而当调度周期为周时，调度间隔为星期的英文，如：每周一、周二调度时，schedule_interval为MONDAY,TUESDAY
  schedule_start_time
    string    调度开始时间
  schedule_end_time
    string    调度结束时间
  create_time
    integer    最近运行时间,13位时间戳(精确到毫秒)
  last_run_time
    integer    最近运行时间,13位时间戳(精确到毫秒)
  sub_rules.[N].[N].id
    integer    子规则ID
  sub_rules.[N].[N].sub_rule_name
    string    子规则名称
  sub_rules.[N].[N].type
    string    SingleDatabase:库级规则，SingleTable:表级规则,SingleColumn:字段级规则,CrossColumn:跨字段规则,Customize:自定义规则
  sub_rules.[N].[N].template_id
    integer    规则模板ID
  sub_rules.[N].[N].connection
    string    数据连接ID
  sub_rules.[N].[N].connection_type
    string    数据连接类型
  sub_rules.[N].[N].databases
    string    数据库名，当存在多个值时以逗号分隔
  sub_rules.[N].[N].sql
    string    自定义规则中的SQL脚本
  sub_rules.[N].[N].tables
    string    表名，当存在多个值时以逗号分隔
  sub_rules.[N].[N].reference_tables
    string    对照表名，当存在多个值时以逗号分隔
  sub_rules.[N].[N].columns
    string    字段名，当存在多个值时以逗号分隔
  sub_rules.[N].[N].reference_columns
    string    对照列名，当存在多个值时以逗号分隔
  sub_rules.[N].[N].dimension
    string    维度
  sub_rules.[N].[N].queue
    string    DLI队列
  sub_rules.[N].[N].regular_expression
    string    当规则模板为正则表达式校验时的正则表达式
  sub_rules.[N].[N].template_arguments
    string    模板参数
  sub_rules.[N].[N].weight
    integer    规则权重
  sub_rules.[N].[N].calculation_range
    string    计算范围
  sub_rules.[N].[N].calculation_range_sql
    string    计算范围SQL
  sub_rules.[N].[N].alarm_condition
    string    告警表达式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_condition": null,
  "alarm_notify": false,
  "alarm_notify_topic": null,
  "alarm_notify_type": null,
  "category_id": 0,
  "create_time": 1661413275050,
  "description": "",
  "id": 1012386182149165000,
  "last_run_time": null,
  "level": "SUGGEST",
  "name": "test",
  "schedule_end_time": null,
  "schedule_interval": null,
  "schedule_period": null,
  "schedule_start_time": null,
  "schedule_type": "ONCE",
  "sub_rules": [
    [
      {
        "alarm_condition": "${1_1}\u003e${2_1}",
        "calculation_range": "FULL_SCAN",
        "calculation_range_sql": "",
        "columns": "",
        "connection": "43b9e6315eda4918970cfcbbbfb74cb1",
        "connection_type": "DLI",
        "databases": "1_database",
        "dimension": null,
        "id": 1012386182602149900,
        "queue": "dlf_notdelete",
        "reference_columns": null,
        "reference_tables": null,
        "regular_expression": null,
        "sql": "",
        "sub_rule_name": "qew",
        "tables": "1_database.dqc_test2",
        "template_arguments": null,
        "template_id": 1,
        "type": "SingleTable",
        "weight": 5
      },
      {
        "alarm_condition": "${1_1}\u003e${2_1}",
        "calculation_range": "FULL_SCAN",
        "calculation_range_sql": "",
        "columns": "",
        "connection": "43b9e6315eda4918970cfcbbbfb74cb1",
        "connection_type": "DLI",
        "databases": "1_database",
        "dimension": null,
        "id": 1012386182631510000,
        "queue": "dlf_notdelete",
        "reference_columns": null,
        "reference_tables": null,
        "regular_expression": null,
        "sql": "",
        "sub_rule_name": "qew",
        "tables": "1_database.dqc_test2",
        "template_arguments": null,
        "template_id": 1,
        "type": "SingleTable",
        "weight": 5
      }
    ]
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
