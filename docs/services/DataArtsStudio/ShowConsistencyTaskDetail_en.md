# ShowConsistencyTaskDetail

This API is used to obtain the details of a comparison job.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/consistency-tasks/{{id}}`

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
    required    string    path    Comparison job ID
```

## Examples

```bash
hcloud DataArtsStudio ShowConsistencyTaskDetail --cli-profile=profileName --project_id=value --workspace=value --id=value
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
  schedule_period
    string    Scheduling period. The value can be **MINUTE**, **HOUR**, **DAY**, or **WEEK**.
  schedule_interval
    string    Scheduling interval. When the scheduling period is minute, hour, or day, the scheduling interval is a number. When the scheduling period is week, the scheduling interval is days in a week, for example, MONDAY,TUESDAY.
  schedule_start_time
    string    Start time of the scheduling
  schedule_end_time
    string    Scheduling end time
  create_time
    integer    Last running time. The value is a 13-digit timestamp accurate to millisecond.
  last_run_time
    integer    Last running time. The value is a 13-digit timestamp accurate to millisecond.
  sub_rules.[N].[N].id
    integer    Sub-rule ID
  sub_rules.[N].[N].sub_rule_name
    string    Sub-rule name
  sub_rules.[N].[N].type
    string    Rule type. **SingleDatabase** indicates a database-level rule; **SingleTable** indicates a table-level rule; **SingleColumn** indicates a field-level rule; **CrossColumn** indicates a cross-field rule; **Customize** indicates a custom rule.
  sub_rules.[N].[N].template_id
    integer    Rule template ID
  sub_rules.[N].[N].connection
    string    Data connection ID
  sub_rules.[N].[N].connection_type
    string    Data connection type
  sub_rules.[N].[N].databases
    string    Database name. Use commas (,) to separate multiple values.
  sub_rules.[N].[N].sql
    string    SQL script in the custom rule
  sub_rules.[N].[N].tables
    string    Table names. Use commas (,) to separate multiple values.
  sub_rules.[N].[N].reference_tables
    string    Reference table name. Use commas (,) to separate multiple values.
  sub_rules.[N].[N].columns
    string    Field name. Use commas (,) to separate multiple values.
  sub_rules.[N].[N].reference_columns
    string    Reference column name. Use commas (,) to separate multiple values.
  sub_rules.[N].[N].dimension
    string    Dimension
  sub_rules.[N].[N].queue
    string    DLI queue
  sub_rules.[N].[N].regular_expression
    string    Regular expression as the rule template
  sub_rules.[N].[N].template_arguments
    string    Template parameters
  sub_rules.[N].[N].weight
    integer    Rule weight
  sub_rules.[N].[N].calculation_range
    string    Calculation range
  sub_rules.[N].[N].calculation_range_sql
    string    Calculation range SQL
  sub_rules.[N].[N].alarm_condition
    string    Alarm expression
```

## Output Examples

### Successful response example (HTTP 200)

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
