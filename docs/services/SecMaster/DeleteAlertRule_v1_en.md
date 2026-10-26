# DeleteAlertRule

This API is used to delete an alert rule.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster DeleteAlertRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster DeleteAlertRule/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster DeleteAlertRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  deleted
    boolean    Whether to delete.
  fail_list.[N].create_by
    string    Creator.
  fail_list.[N].create_time
    integer    Creation time.
  fail_list.[N].custom_properties.{*}
    string    Custom extension information.
  fail_list.[N].delete_time
    integer    Deletion time.
  fail_list.[N].event_grouping
    boolean    Alert group.
  fail_list.[N].pipe_id
    string    Data pipeline ID.
  fail_list.[N].pipe_name
    string    Data pipeline name.
  fail_list.[N].query
    string    Query statement.
  fail_list.[N].query_type
    string    **Definition**
    Query syntax type.
    - SQL query
    **Constraints**
    N/A
    **Range**
    - SQL
    **Default Value**
    SQL
  fail_list.[N].rule_id
    string    Alert rule ID.
  fail_list.[N].rule_name
    string    Alert rule name.
  fail_list.[N].schedule.delay_interval
    integer    Delay interval.
  fail_list.[N].schedule.frequency_interval
    integer    Scheduling interval.
  fail_list.[N].schedule.frequency_unit
    string    **Definition**
    Scheduling interval unit.
    - **MINUTE10**: 10 minutes
    - **HOUR**: Hourly
    - **DAY**: daily
    
    **Constraints**
    N/A
    **Range**
    - MINUTE
    - HOUR
    - DAY
    
    **Default Value**
    N/A
  fail_list.[N].schedule.overtime_interval
    integer    Timeout Interval.
  fail_list.[N].schedule.period_interval
    integer    Time window interval.
  fail_list.[N].schedule.period_unit
    string    **Definition**
    Time window unit.
    - **MINUTE10**: 10 minutes
    - **HOUR**: Hourly
    - **DAY**: daily
    
    **Constraints**
    N/A
    **Range**
    - MINUTE
    - HOUR
    - DAY
    
    **Default Value**
    N/A
  fail_list.[N].severity
    string    **Definition**
    Status.
    - **TIPS**: informational
    - **LOW**: low risk
    - **MEDIUM**: medium risk
    - **HIGH**: high risk
    - **FATAL**: critical
    **Constraints**
    N/A
    **Range**
    - **TIPS**
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - **FATAL**
    **Default Value**
    - **MEDIUM**
  fail_list.[N].status
    string    **Definition**
    Status.
    - **ENABLED**: enabled
    - **DISABLED**: disabled
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  fail_list.[N].triggers.[N].accumulated_times
    integer    Accumulated times.
  fail_list.[N].triggers.[N].expression
    string    Expression.
  fail_list.[N].triggers.[N].mode
    string    **Definition**
    Metric mode.
    - **COUNT**: Number of counts
    
    **Constraints**
    N/A
    **Range**
    - COUNT
    
    **Default Value**
    N/A
  fail_list.[N].triggers.[N].operator
    string    **Definition**
    Operator type.
    - **GT**: greater than
    - **LT**: less than
    - **EQ**: equal to
    - **NE**: not equal to
    
    **Constraints**
    N/A
    **Range**
    - GT
    - LT
    - EQ
    - NE
    
    **Default Value**
    N/A
  fail_list.[N].triggers.[N].severity
    string    **Definition**
    Alert severity.
    - **TIPS**: informational
    - **LOW**: low risk
    - **MEDIUM**: medium risk
    - **HIGH**: high risk
    - **FATAL**: critical
    
    **Constraints**
    N/A
    **Range**
    - TIPS
    - LOW
    - MEDIUM
    - HIGH
    - FATAL
    
    **Default Value**
    N/A
  fail_list.[N].update_by
    string    Updater.
  fail_list.[N].update_time
    integer    Update time.
  success_list.[N].create_by
    string    Creator.
  success_list.[N].create_time
    integer    Creation time.
  success_list.[N].custom_properties.{*}
    string    Custom extension information.
  success_list.[N].delete_time
    integer    Deletion time.
  success_list.[N].event_grouping
    boolean    Alert group.
  success_list.[N].pipe_id
    string    Data pipeline ID.
  success_list.[N].pipe_name
    string    Data pipeline name.
  success_list.[N].query
    string    Query statement.
  success_list.[N].query_type
    string    **Definition**
    Query syntax type.
    - SQL query
    **Constraints**
    N/A
    **Range**
    - SQL
    **Default Value**
    SQL
  success_list.[N].rule_id
    string    Alert rule ID.
  success_list.[N].rule_name
    string    Alert rule name.
  success_list.[N].schedule.delay_interval
    integer    Delay interval.
  success_list.[N].schedule.frequency_interval
    integer    Scheduling interval.
  success_list.[N].schedule.frequency_unit
    string    **Definition**
    Scheduling interval unit.
    - **MINUTE10**: 10 minutes
    - **HOUR**: Hourly
    - **DAY**: daily
    
    **Constraints**
    N/A
    **Range**
    - MINUTE
    - HOUR
    - DAY
    
    **Default Value**
    N/A
  success_list.[N].schedule.overtime_interval
    integer    Timeout Interval.
  success_list.[N].schedule.period_interval
    integer    Time window interval.
  success_list.[N].schedule.period_unit
    string    **Definition**
    Time window unit.
    - **MINUTE10**: 10 minutes
    - **HOUR**: Hourly
    - **DAY**: daily
    
    **Constraints**
    N/A
    **Range**
    - MINUTE
    - HOUR
    - DAY
    
    **Default Value**
    N/A
  success_list.[N].severity
    string    **Definition**
    Status.
    - **TIPS**: informational
    - **LOW**: low risk
    - **MEDIUM**: medium risk
    - **HIGH**: high risk
    - **FATAL**: critical
    **Constraints**
    N/A
    **Range**
    - **TIPS**
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - **FATAL**
    **Default Value**
    - **MEDIUM**
  success_list.[N].status
    string    **Definition**
    Status.
    - **ENABLED**: enabled
    - **DISABLED**: disabled
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  success_list.[N].triggers.[N].accumulated_times
    integer    Accumulated times.
  success_list.[N].triggers.[N].expression
    string    Expression.
  success_list.[N].triggers.[N].mode
    string    **Definition**
    Metric mode.
    - **COUNT**: Number of counts
    
    **Constraints**
    N/A
    **Range**
    - COUNT
    
    **Default Value**
    N/A
  success_list.[N].triggers.[N].operator
    string    **Definition**
    Operator type.
    - **GT**: greater than
    - **LT**: less than
    - **EQ**: equal to
    - **NE**: not equal to
    
    **Constraints**
    N/A
    **Range**
    - GT
    - LT
    - EQ
    - NE
    
    **Default Value**
    N/A
  success_list.[N].triggers.[N].severity
    string    **Definition**
    Alert severity.
    - **TIPS**: informational
    - **LOW**: low risk
    - **MEDIUM**: medium risk
    - **HIGH**: high risk
    - **FATAL**: critical
    
    **Constraints**
    N/A
    **Range**
    - TIPS
    - LOW
    - MEDIUM
    - HIGH
    - FATAL
    
    **Default Value**
    N/A
  success_list.[N].update_by
    string    Updater.
  success_list.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "deleted": true,
  "fail_list": [],
  "success_list": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
