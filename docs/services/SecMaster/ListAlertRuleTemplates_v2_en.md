# ListAlertRuleTemplates

This API is used to query the list of alert rule templates.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates`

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
    optional    integer    query    **Definition**
    Data query limit.
    **Range**
    0-1000
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --severity
    optional    string    query    **Definition**
    Alert severity.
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
    N/A
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
  --status
    optional    string    query    **Definition**
    Status.
    - **ENABLED**
    - **DISABLED**
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  --template_name
    optional    string    query    Template name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListAlertRuleTemplates/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListAlertRuleTemplates/v2 --skeleton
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
    "severity": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "template_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListAlertRuleTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].accumulated_times
    integer    Accumulated times.
  records.[N].alert_description
    string    Alert description.
  records.[N].alert_name
    string    Alert name.
  records.[N].alert_remediation
    string    Alert clearance.
  records.[N].alert_type.{*}
    string    Map<String,String>
  records.[N].create_by
    string    IAM user ID.
  records.[N].create_time
    integer    Timestamp, in ms.
  records.[N].custom_properties.{*}
    string    Map<String,String>
  records.[N].description
    string    Alert rule template description.
  records.[N].event_grouping
    boolean    Alert group.
  records.[N].job_mode
    string    **Definition**
    Job mode.
    - **STREAMING**: streaming processing
    - **BATCH**: batch processing
    - **SEARCH**: retrieval
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - BATCH
    - SEARCH
    
    **Default Value**
    N/A
  records.[N].process_status
    string    **Definition**
    Handling status.
    - **COMPLETED**: completed
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **ENABLING**: being enabled
    - **DISABLING**: being disabled
    - **DELETING**: being deleted
    - **CREATE_FAILED**: creation failed
    - **UPDATE_FAILED**: update failed
    - **ENABLE_FAILED**: enabling failed
    - **DISABLE_FAILED**: disabling failed
    - **DELETE_FAILED**: deletion failed
    - **RECOVERING**: being recovered
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - ENABLING
    - DISABLING
    - DELETING
    - CREATE_FAILED
    - UPDATE_FAILED
    - ENABLE_FAILED
    - DISABLE_FAILED
    - DELETE_FAILED
    - RECOVERING
    
    **Default Value**
    N/A
  records.[N].query
    string    Query statement.
  records.[N].query_type
    string    **Definition**
    Query type.
    - **SQL**: SQL query
    - **CBSL**: CBSL query
    
    **Constraints**
    N/A
    **Range**
    - SQL
    - CBSL
    
    **Default Value**
    N/A
  records.[N].schedule.delay_interval
    integer    Integer duration.
  records.[N].schedule.frequency_interval
    integer    Integer duration.
  records.[N].schedule.frequency_unit
    string    **Definition**
    Frequency unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    
    **Default Value**
    N/A
  records.[N].schedule.overtime_interval
    integer    Integer duration.
  records.[N].schedule.period_interval
    integer    Integer duration.
  records.[N].schedule.period_unit
    string    **Definition**
    Frequency unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    
    **Default Value**
    N/A
  records.[N].severity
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
    - **TIPS**
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - **FATAL**
    
    **Default Value**
    N/A
  records.[N].simulation
    boolean    Simulation or not.
  records.[N].status
    string    **Definition**
    Status.
    - **ENABLED**
    - **DISABLED**
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  records.[N].suppresion
    boolean    Alert suppression.
  records.[N].table_name
    string    Table name.
  records.[N].template_id
    string    UUID
  records.[N].template_name
    string    Template name.
  records.[N].triggers.[N].accumulated_times
    integer    Accumulated times.
  records.[N].triggers.[N].expression
    string    Expression.
  records.[N].triggers.[N].job_id
    string    UUID
  records.[N].triggers.[N].mode
    string    **Definition**
    Mode.
    - **COUNT**: counting
    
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
    - **TIPS**
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - **FATAL**
    
    **Default Value**
    N/A
  records.[N].update_by
    string    IAM user ID.
  records.[N].update_time
    integer    Timestamp, in ms.
  records.[N].update_time_by_user
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "accumulated_times": 1,
      "alert_description": "all_count",
      "alert_name": "all_count",
      "alert_remediation": "all_count",
      "create_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "create_time": 1676447085981,
      "description": "all_count",
      "event_grouping": false,
      "job_mode": "SEARCH",
      "process_status": "COMPLETED",
      "query": "not response_code='200' | select *, count(distinct remote_ip.keyword) as ip_count,count(distinct url) as url_count,count(*) as all_count group by http_host having (ip_count \u003e 100 and (url_count \u003e1000 or all_count \u003e 100000))",
      "query_type": "SQL",
      "severity": "MEDIUM",
      "simulation": false,
      "status": "ENABLED",
      "table_name": "sec-waf-access",
      "template_id": "83444427-b923-4fff-9022-f380a576bd20",
      "template_name": "all_count",
      "update_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "update_time": 1676447086162
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
