# ShowAlertRule

This API is used to query an alert rule.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    path    Alert rule ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowAlertRule/v1 --cli-profile=profileName --project_id=value --rule_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_by
    string    Creator.
  create_time
    integer    Creation time.
  custom_properties.{*}
    string    Custom extension information.
  delete_time
    integer    Deletion time.
  event_grouping
    boolean    Alert group.
  pipe_id
    string    Data pipeline ID.
  pipe_name
    string    Data pipeline name.
  query
    string    Query statement.
  query_type
    string    **Definition**
    Query syntax type.
    - SQL query
    **Constraints**
    N/A
    **Range**
    - SQL
    **Default Value**
    SQL
  rule_id
    string    Alert rule ID.
  rule_name
    string    Alert rule name.
  schedule.delay_interval
    integer    Delay interval.
  schedule.frequency_interval
    integer    Scheduling interval.
  schedule.frequency_unit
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
  schedule.overtime_interval
    integer    Timeout Interval.
  schedule.period_interval
    integer    Time window interval.
  schedule.period_unit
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
  severity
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
  status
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
  triggers.[N].accumulated_times
    integer    Accumulated times.
  triggers.[N].expression
    string    Expression.
  triggers.[N].mode
    string    **Definition**
    Metric mode.
    - **COUNT**: Number of counts
    
    **Constraints**
    N/A
    **Range**
    - COUNT
    
    **Default Value**
    N/A
  triggers.[N].operator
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
  triggers.[N].severity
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
  update_by
    string    Updater.
  update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_by": "582dd19dd99d4505a1d7929dc943b169",
  "create_time": 1665221214,
  "custom_properties": {
    "maintainer": "isap",
    "references": "https://localhost/references"
  },
  "delete_time": 0,
  "event_grouping": true,
  "pipe_id": "772fb35b-83bc-46c9-a0b1-ebe31070a889",
  "query": "* | select status, count(*) as count group by status",
  "query_type": "SQL",
  "rule_id": "443a0117-1aa4-4595-ad4a-796fad4d4950",
  "rule_name": "Alert rule",
  "schedule": {
    "delay_interval": 2,
    "frequency_interval": 5,
    "frequency_unit": "MINUTE",
    "overtime_interval": 10,
    "period_interval": 5,
    "period_unit": "MINUTE"
  },
  "severity": "TIPS",
  "status": "ENABLED",
  "triggers": [
    {
      "expression": 10,
      "mode": "COUNT",
      "operator": "GT",
      "severity": "TIPS"
    }
  ],
  "update_by": "582dd19dd99d4505a1d7929dc943b169",
  "update_time": 1665221214
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
