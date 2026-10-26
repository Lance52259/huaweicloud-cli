# ListAlertRules

This API is used to list alert rules.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    optional    integer    query    Number of records.
  --offset
    optional    integer    query    Offset.
  --pipe_id
    optional    string    query    Data pipeline ID.
  --rule_id
    optional    string    query    Alert rule ID.
  --rule_name
    optional    string    query    Alert rule name.
  --severity
    optional    array<string>    query    **Definition**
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
  --sort_dir
    optional    string    query    **Definition**
    Directory sorting.
    - **asc**: ascending order
    - **desc**: descending order
    
    **Constraints**
    N/A
    **Range**
    - asc
    - desc
    
    **Default Value**
    N/A
  --sort_key
    optional    string    query    Sort field.
  --status
    optional    array<string>    query    **Definition**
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListAlertRules/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListAlertRules/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "pipe_id": "value",
    "rule_id": "value",
    "rule_name": "value",
    "severity": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListAlertRules/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total quantity.
  records.[N].create_by
    string    Creator.
  records.[N].create_time
    integer    Creation time.
  records.[N].custom_properties.{*}
    string    Custom extension information.
  records.[N].delete_time
    integer    Deletion time.
  records.[N].event_grouping
    boolean    Alert group.
  records.[N].pipe_id
    string    Data pipeline ID.
  records.[N].pipe_name
    string    Data pipeline name.
  records.[N].query
    string    Query statement.
  records.[N].query_type
    string    **Definition**
    Query syntax type.
    - SQL query
    **Constraints**
    N/A
    **Range**
    - SQL
    **Default Value**
    SQL
  records.[N].rule_id
    string    Alert rule ID.
  records.[N].rule_name
    string    Alert rule name.
  records.[N].schedule.delay_interval
    integer    Delay interval.
  records.[N].schedule.frequency_interval
    integer    Scheduling interval.
  records.[N].schedule.frequency_unit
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
  records.[N].schedule.overtime_interval
    integer    Timeout Interval.
  records.[N].schedule.period_interval
    integer    Time window interval.
  records.[N].schedule.period_unit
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
  records.[N].severity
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
  records.[N].status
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
  records.[N].triggers.[N].accumulated_times
    integer    Accumulated times.
  records.[N].triggers.[N].expression
    string    Expression.
  records.[N].triggers.[N].mode
    string    **Definition**
    Metric mode.
    - **COUNT**: Number of counts
    
    **Constraints**
    N/A
    **Range**
    - COUNT
    
    **Default Value**
    N/A
  records.[N].triggers.[N].operator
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
  records.[N].triggers.[N].severity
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
  records.[N].update_by
    string    Updater.
  records.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 9223372036854776000,
  "records": [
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
