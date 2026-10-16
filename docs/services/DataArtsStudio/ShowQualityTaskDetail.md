# ShowQualityTaskDetail

获取质量作业详情。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/quality-tasks/{{id}}`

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
    required    string    path    质量作业ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowQualityTaskDetail --cli-profile=profileName --project_id=value --workspace=value --id=value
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
  schedule_start_date
    string    调度开始日期
  schedule_end_date
    string    调度结束日期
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
  sub_rules.[N].id
    integer    子规则ID
  sub_rules.[N].sub_rule_name
    string    子规则名称
  sub_rules.[N].type
    string    SingleDatabase:库级规则，SingleTable:表级规则,SingleColumn:字段级规则,CrossColumn:跨字段规则,Customize:自定义规则
  sub_rules.[N].template_id
    integer    规则模板ID
  sub_rules.[N].connection
    string    数据连接ID
  sub_rules.[N].connection_type
    string    数据连接类型
  sub_rules.[N].databases
    string    数据库名，当存在多个值时以逗号分隔
  sub_rules.[N].sql
    string    自定义规则中的SQL脚本，系统内置规则时返回
  sub_rules.[N].tables
    string    表名，当存在多个值时以逗号分隔
  sub_rules.[N].reference_tables
    string    跨字段规则中的参考表名，当存在多个值时以逗号分隔
  sub_rules.[N].columns
    string    字段名，当存在多个值时以逗号分隔
  sub_rules.[N].reference_columns
    string    跨字段规则中的参考字段名，当存在多个值时以逗号分隔
  sub_rules.[N].ignore_error
    boolean    是否忽视规则错误
  sub_rules.[N].dimension
    string    维度
  sub_rules.[N].queue
    string    DLI队列
  sub_rules.[N].regular_expression
    string    当规则模板为正则表达式校验时的正则表达式
  sub_rules.[N].template_arguments
    string    模板参数
  sub_rules.[N].weight
    integer    规则权重
  sub_rules.[N].calculation_range
    string    计算范围
  sub_rules.[N].calculation_range_sql
    string    计算范围SQL
  sub_rules.[N].alarm_condition
    string    告警表达式
  sub_rules.[N].export_abnormal_table
    boolean    是否导出异常数据
  sub_rules.[N].abnormal_table_database
    string    异常表数据库
  sub_rules.[N].abnormal_table_schema
    string    异常表Schema
  sub_rules.[N].abnormal_table
    string    异常字段所在的表
  sub_rules.[N].abnormal_table_prefix
    string    异常表前缀
  sub_rules.[N].abnormal_table_suffix
    string    异常表后缀
  sub_rules.[N].abnormal_table_columns
    string    异常字段名，当存在多个值时以逗号分隔
  sub_rules.[N].abnormal_table_sql
    string    异常表SQL
  sub_rules.[N].abnormal_table_out_config
    boolean    异常表是否输出规则配置
  sub_rules.[N].abnormal_table_include_null_value
    boolean    异常表是否包含空值
  sub_rules.[N].abnormal_table_out_data_number
    integer    异常表输出行数, 0代表全量输出
  sub_rules.[N].score_switch
    boolean    是否开启质量评分
  sub_rules.[N].score_schema
    string    质量评分表所在schema
  sub_rules.[N].score_table
    string    质量评分表名
  sub_rules.[N].score_expression
    string    质量评分表达式
  schedule_cron
    string    调度cron表达式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_condition": "",
  "alarm_notify": false,
  "alarm_notify_topic": "",
  "alarm_notify_type": null,
  "category_id": 1012384968858652700,
  "create_time": 1661413102000,
  "description": "",
  "id": 1012385458115825700,
  "last_run_time": 1661413281000,
  "level": "SUGGEST",
  "name": "test",
  "schedule_cron": "",
  "schedule_end_date": null,
  "schedule_end_time": null,
  "schedule_interval": null,
  "schedule_period": null,
  "schedule_start_date": null,
  "schedule_start_time": null,
  "schedule_type": "ONCE",
  "sub_rules": [
    {
      "abnormal_table": "",
      "abnormal_table_columns": null,
      "abnormal_table_database": null,
      "abnormal_table_include_null_value": false,
      "abnormal_table_out_config": false,
      "abnormal_table_out_data_number": 0,
      "abnormal_table_prefix": null,
      "abnormal_table_schema": null,
      "abnormal_table_sql": "",
      "abnormal_table_suffix": null,
      "alarm_condition": "${1}\u003c0",
      "calculation_range": "FULL_SCAN",
      "calculation_range_sql": null,
      "columns": "",
      "connection": "43b9e6315eda4918970cfcbbbfb74cb1",
      "connection_type": "DLI",
      "databases": "1_database",
      "dimension": "Accuracy",
      "export_abnormal_table": false,
      "id": 1012385458417815600,
      "ignore_error": false,
      "queue": "dlf_notdelete",
      "reference_columns": null,
      "reference_tables": null,
      "regular_expression": null,
      "score_expression": "",
      "score_schema": null,
      "score_switch": false,
      "score_table": null,
      "sql": "select count(1) from 1_database.dqc_test2 where 1=1  ",
      "sub_rule_name": "qwe",
      "tables": "1_database.dqc_test2",
      "template_arguments": "",
      "template_id": 1,
      "type": "SingleTable",
      "weight": 5
    }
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
