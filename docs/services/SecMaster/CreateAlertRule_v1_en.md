# CreateAlertRule

This API is used to create an alert rule.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --alert_name
    required    string    body    Alert name.
  --pipe_id
    required    string    body    Data pipeline ID.
  --pipe_name
    required    string    body    Pipeline name.
  --query
    required    string    body    Query statement.
  --rule_name
    required    string    body    Alert rule name.
  --schedule.frequency_interval
    required    integer    body    Scheduling interval.
  --schedule.frequency_unit
    required    string    body    **Definition**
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
  --schedule.period_interval
    required    integer    body    Time window interval.
  --schedule.period_unit
    required    string    body    **Definition**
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
  --triggers.[N].expression
    required    string    body    Expression.
  --accumulated_times
    optional    integer    body    Executions.
  --alert_description
    optional    string    body    Alert description.
  --alert_remediation
    optional    string    body    Handling suggestions.
  --alert_type.{*}
    optional    string    body    Alert type, which is obtained through the API for querying the data class list.
  --custom_properties.{*}
    optional    string    body    Custom extension information.
  --description
    optional    string    body    Description.
  --event_grouping
    optional    boolean    body    Alert group.
  --query_type
    optional    string    body    **Definition**
    Query syntax type.
    - SQL query
    **Constraints**
    N/A
    **Range**
    - SQL
    **Default Value**
    SQL
  --schedule.delay_interval
    optional    integer    body    Delay interval.
  --schedule.overtime_interval
    optional    integer    body    Timeout Interval.
  --severity
    optional    string    body    **Definition**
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
  --simulation
    optional    boolean    body    Simulated alerts.
  --status
    optional    string    body    **Definition**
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
  --suppression
    optional    boolean    body    Alert suppression.
  --triggers.[N].accumulated_times
    optional    integer    body    Accumulated times.
  --triggers.[N].mode
    optional    string    body    **Definition**
    Metric mode.
    - **COUNT**: Number of counts
    
    **Constraints**
    N/A
    **Range**
    - COUNT
    
    **Default Value**
    N/A
  --triggers.[N].operator
    optional    string    body    **Definition**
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
  --triggers.[N].severity
    optional    string    body    **Definition**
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateAlertRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateAlertRule/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "accumulated_times": 0,
    "alert_description": "string",
    "alert_name": "string",
    "alert_remediation": "string",
    "alert_type": {
      "{*}": "value"
    },
    "custom_properties": {
      "{*}": "value"
    },
    "description": "string",
    "event_grouping": true,
    "pipe_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
    "pipe_name": "string",
    "query": "string",
    "query_type": "SQL",
    "rule_name": "Rule name",
    "schedule": {
      "delay_interval": 0,
      "frequency_interval": 0,
      "frequency_unit": "MINUTE",
      "overtime_interval": 0,
      "period_interval": 0,
      "period_unit": "MINUTE"
    },
    "severity": "TIPS",
    "simulation": true,
    "status": "ENABLED",
    "suppression": true,
    "triggers": [
      {
        "accumulated_times": 0,
        "expression": "string",
        "mode": "COUNT",
        "operator": "EQ",
        "severity": "TIPS"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateAlertRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
