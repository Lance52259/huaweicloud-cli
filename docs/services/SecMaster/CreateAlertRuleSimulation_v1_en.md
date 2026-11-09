# CreateAlertRuleSimulation

This API is used to simulate an alert rule.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/simulation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --from
    required    integer    body    Start time.
  --pipe_id
    required    string    body    Data pipeline ID.
  --query
    required    string    body    Query statement.
  --to
    required    integer    body    End time.
  --triggers.[N].expression
    required    string    body    Expression.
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

Run `hcloud SecMaster CreateAlertRuleSimulation/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateAlertRuleSimulation/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_grouping": true,
    "from": 0,
    "pipe_id": "ead2769b-afb0-45dd-b9fa-a2953e6ac82f",
    "query": "string",
    "query_type": "SQL",
    "to": 0,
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
hcloud SecMaster CreateAlertRuleSimulation/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alert_count
    integer    Number of alerts.
  severity
    string    Severity. The options are **Informational**, **Low**, **Medium**, **High**, and **Critical**. (TIPS, LOW, MEDIUM, HIGH, FATAL)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alert_count": 100,
  "severity": "TIPS"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
