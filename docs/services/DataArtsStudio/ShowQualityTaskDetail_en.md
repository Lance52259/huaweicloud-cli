# ShowQualityTaskDetail

This API is used to obtain the details of a quality job.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/quality-tasks/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --id
    required    string    path    Quality job ID
```

## Examples

```bash
hcloud DataArtsStudio ShowQualityTaskDetail --cli-profile=profileName --project_id=value --workspace=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    ID
  name
    string    Job name
  description
    string    Job description
  category_id
    integer    Catalog ID
  level
    string    Level. The value can be **SUGGEST**, **MINOR**, **MAJOR**, or **FATAL**.
  alarm_condition
    string    Unified alarm condition
  alarm_notify
    boolean    Whether to enable alarm notifications
  alarm_notify_type
    string    Notification type. **TRIGGER_ALARM** indicates that an alarm is triggered; **RUN_SUCCESS** indicates that the execution is successful; **TRIGGER_ALARM_AND_RUNNING_SUCCESS** indicates that an alarm is triggered and the execution is successful.
  alarm_notify_topic
    string    Notification topic name
  schedule_type
    string    Scheduling type. The value can be **ONCE** (one-time scheduling) or **PERIODIC** (periodic scheduling).
  schedule_start_date
    string    Scheduling start date
  schedule_end_date
    string    Scheduling end date
  schedule_period
    string    Scheduling period. The value can be **MINUTE**, **HOUR**, **DAY**, or **WEEK**.
  schedule_interval
    string    Scheduling interval. When the scheduling period is minute, hour, or day, the scheduling interval is a number. When the scheduling period is week, the scheduling interval is days in a week, for example, MONDAY,TUESDAY.
  schedule_start_time
    string    Scheduling start time
  schedule_end_time
    string    Scheduling end time
  create_time
    integer    Creation time. The value is a 13-digit timestamp accurate to millisecond.
  last_run_time
    integer    Last run time. The value is a 13-digit timestamp accurate to millisecond.
  sub_rules.[N].id
    integer    Sub-rule ID
  sub_rules.[N].sub_rule_name
    string    Sub-rule name
  sub_rules.[N].type
    string    Rule type. **SingleDatabase** indicates a database-level rule; **SingleTable** indicates a table-level rule; **SingleColumn** indicates a field-level rule; **CrossColumn** indicates a cross-field rule; **Customize** indicates a custom rule.
  sub_rules.[N].template_id
    integer    Rule template ID
  sub_rules.[N].connection
    string    Data connection ID
  sub_rules.[N].connection_type
    string    Data connection type
  sub_rules.[N].databases
    string    Database name. Use commas (,) to separate multiple values.
  sub_rules.[N].sql
    string    SQL script in a custom rule, which is returned for a system rule
  sub_rules.[N].tables
    string    Table names. Use commas (,) to separate multiple values.
  sub_rules.[N].reference_tables
    string    Reference table names in a cross-field rule. Use commas (,) to separate multiple values.
  sub_rules.[N].columns
    string    Field name. Use commas (,) to separate multiple values.
  sub_rules.[N].reference_columns
    string    Reference field names in a cross-field rule. Use commas (,) to separate multiple values.
  sub_rules.[N].ignore_error
    boolean    Whether to ignore rule errors
  sub_rules.[N].dimension
    string    Dimension
  sub_rules.[N].queue
    string    DLI queue
  sub_rules.[N].regular_expression
    string    Regular expression as the rule template
  sub_rules.[N].template_arguments
    string    Template parameters
  sub_rules.[N].weight
    integer    Rule weight
  sub_rules.[N].calculation_range
    string    Calculation range
  sub_rules.[N].calculation_range_sql
    string    Calculation range SQL
  sub_rules.[N].alarm_condition
    string    Alarm expression
  sub_rules.[N].export_abnormal_table
    boolean    Whether to export abnormal data
  sub_rules.[N].abnormal_table_database
    string    Database where the abnormal table is located
  sub_rules.[N].abnormal_table_schema
    string    Schema of an abnormal table
  sub_rules.[N].abnormal_table
    string    Table where the abnormal field is located
  sub_rules.[N].abnormal_table_prefix
    string    Prefix of the table with dirty data
  sub_rules.[N].abnormal_table_suffix
    string    Suffix of the table with dirty data
  sub_rules.[N].abnormal_table_columns
    string    Name of the abnormal field. Use commas (,) to separate multiple values.
  sub_rules.[N].abnormal_table_sql
    string    Abnormal table SQL
  sub_rules.[N].abnormal_table_out_config
    boolean    Whether the abnormal table outputs rule configuration
  sub_rules.[N].abnormal_table_include_null_value
    boolean    Whether the abnormal table contains null values
  sub_rules.[N].abnormal_table_out_data_number
    integer    Number of rows output from the abnormal table. Value **0** indicates that all rows are output.
  sub_rules.[N].score_switch
    boolean    Whether to enable quality scoring
  sub_rules.[N].score_schema
    string    Schema where the quality scoring table is located
  sub_rules.[N].score_table
    string    Name of the quality scoring table
  sub_rules.[N].score_expression
    string    Quality scoring expression
  schedule_cron
    string    Scheduling cron expression
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
