# ShowSqlAutoSqlLimiting

This API is used to query auto throttling rules.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/auto-sql-limiting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_ids.[N]
    required    array<string>    body    **Definition**
    
    List of node IDs.
    
    To obtain this value, see [Querying Details of a DB Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html).
    
    **Constraints**
    
    The node role must be the primary node.
    
    **Range**
    
    Each node ID contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowSqlAutoSqlLimiting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowSqlAutoSqlLimiting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowSqlAutoSqlLimiting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].node_id
    string    **Definition**
    
    Node ID.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].start_time
    string    **Definition**
    
    Time when the daily validity period of an auto throttling rule starts.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].end_time
    string    **Definition**
    
    Time when the daily validity period of an auto throttling rule starts.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].condition
    string    **Definition**
    
    Association between the CPU usage and the number of active sessions in the throttling policy.
    
    **Range**
    
    - and
    - or
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].cpu_usage
    integer    **Definition**
    
    CPU usage specified in the throttling policy.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    70–100
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].active_sessions
    integer    **Definition**
    
    Number of active sessions specified in the throttling policy.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1–5000
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].clear_time
    integer    **Definition**
    
    Maximum throttling duration each time (minutes).
    
    **Range**
    
    1–1440
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].duration
    integer    **Definition**
    
    Duration (minutes) of events that meet auto throttling criteria.
    
    **Range**
    
    2–60
    
    **Default Value**
    
    N/A
  auto_sql_limiting_rules.[N].max_concurrency
    integer    **Definition**
    
    Maximum number of concurrent requests.
    
    **Range**
    
    0–1000000000
    
    **Default Value**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_sql_limiting_rules": [
    {
      "active_sessions": 3,
      "clear_time": 3,
      "condition": "and",
      "cpu_usage": 70,
      "duration": 2,
      "end_time": "01:00",
      "max_concurreny": 1000,
      "node_id": "a4e0f43f6ee2459fa3ac27474cb5991cno07",
      "start_time": "00:00"
    }
  ],
  "instance_id": "a4e0f43f6ee2459fa3ac27474cb5991cin07"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
