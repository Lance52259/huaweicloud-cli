# ExportFullSql

Console Full Sql Export

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    body    end time (Unix timestamp), unit: milliseconds
  --start_at
    required    integer    body    start time (Unix timestamp), unit: milliseconds
  --affect_max
    optional    integer    body    maximum affected row count
  --affect_min
    optional    integer    body    minimum affected row count
  --bucket_name
    optional    string    body    OBS bucket name
  --client_ip_list.[N]
    optional    array<string>    body    client IP
  --cost_max
    optional    number    body    maximum execution duration (milliseconds)
  --cost_min
    optional    number    body    minimum execution duration (milliseconds)
  --db_list.[N]
    optional    array<string>    body    database
  --export_column_list.[N]
    optional    array<string>    body    exported column name
  --fuzzy
    optional    boolean    body    whether fuzzy match
  --instance_id
    optional    string    body    Instance ID
  --keyword
    optional    string    body    keyword
  --node_id
    optional    string    body    Node ID
  --operation_list.[N]
    optional    array<string>    body    operation type
  --return_max
    optional    integer    body    maximum returned row count
  --return_min
    optional    integer    body    minimum returned row count
  --scan_max
    optional    integer    body    maximum scanned row count
  --scan_min
    optional    integer    body    minimum scanned row count
  --session_id_list.[N]
    optional    array<integer>    body    Session ID
  --status_list.[N]
    optional    array<integer>    body    execution status (0: success, 1: failure)
  --task_id
    optional    integer    body    Task ID
  --task_ids.[N]
    optional    array<integer>    body    SQL insight task ID list
  --thread_id_list.[N]
    optional    array<integer>    body    Thread ID
  --time_zone
    optional    string    body    timezone
  --trx_id_list.[N]
    optional    array<integer>    body    TransactionID
  --user_list.[N]
    optional    array<string>    body    username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportFullSql --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportFullSql --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "affect_max": 0,
    "affect_min": 0,
    "bucket_name": "string",
    "client_ip_list": [
      {}
    ],
    "cost_max": 0,
    "cost_min": 0,
    "db_list": [
      {}
    ],
    "end_at": 1764245632000,
    "export_column_list": [
      {}
    ],
    "fuzzy": true,
    "instance_id": "string",
    "keyword": "string",
    "node_id": "string",
    "operation_list": [
      {}
    ],
    "return_max": 0,
    "return_min": 0,
    "scan_max": 0,
    "scan_min": 0,
    "session_id_list": [
      {}
    ],
    "start_at": 1764216832000,
    "status_list": [
      {}
    ],
    "task_id": 0,
    "task_ids": [
      {}
    ],
    "thread_id_list": [
      {}
    ],
    "time_zone": "string",
    "trx_id_list": [
      {}
    ],
    "user_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ExportFullSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    integer    Task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
