# PreviewSessionForKillProcessTaskNew

preview kill process task sessions

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/auto-flow/preview-session-for-kill-process-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --task_duration
    required    integer    body    task duration
  --task_type
    required    string    body    task type
  --time
    required    integer    body    session execution time
  --command
    optional    string    body    command type
  --db
    optional    string    body    Database name
  --host
    optional    string    body    database host
  --info
    optional    string    body    SQL information
  --user
    optional    string    body    database user
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS PreviewSessionForKillProcessTaskNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS PreviewSessionForKillProcessTaskNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command": "Query",
    "db": "cds",
    "host": "100.%",
    "info": "select * from das",
    "task_duration": 10,
    "task_type": "auto",
    "time": 5,
    "user": "root"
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
hcloud DAS PreviewSessionForKillProcessTaskNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  processes.[N].id
    integer    Session ID
  processes.[N].user
    string    database user
  processes.[N].host
    string    database host
  processes.[N].db
    string    Database name
  processes.[N].command
    string    command type
  processes.[N].sql_info
    string    SQL information
  processes.[N].state_duration
    integer    current status duration
  processes.[N].state
    string    current status
  data_sync_time
    integer    data synchronization time
  total_count
    integer    SessionTotal count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_sync_time": 0,
  "processes": [
    {
      "command": "string",
      "db": "string",
      "host": "string",
      "id": 0,
      "sql_info": "string",
      "state": "string",
      "state_duration": 0,
      "user": "string"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
