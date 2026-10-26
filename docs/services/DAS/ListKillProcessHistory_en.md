# ListKillProcessHistory

query Kill process history

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-flow/query-kill-process-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    end time (Unix timestamp, milliseconds)
  --page_num
    required    integer    query    page number
  --page_size
    required    integer    query    page size
  --start_time
    required    integer    query    start time (Unix timestamp, milliseconds)
  --node_id
    optional    string    query    Node ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListKillProcessHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListKillProcessHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "node_id": "value",
    "page_num": 1,
    "page_size": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListKillProcessHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  killed_sessions.[N].instance_id
    string    Instance ID
  killed_sessions.[N].node_id
    string    Node ID
  killed_sessions.[N].task_id
    integer    Task ID
  killed_sessions.[N].session_id
    integer    Session ID
  killed_sessions.[N].user
    string    database user
  killed_sessions.[N].host
    string    database host
  killed_sessions.[N].db
    string    Database name
  killed_sessions.[N].command
    string    command type
  killed_sessions.[N].time
    integer    execution time
  killed_sessions.[N].state
    string    status
  killed_sessions.[N].info
    string    information
  killed_sessions.[N].kill_time
    integer    Kill time
  killed_sessions.[N].killed_source
    string    source of session being killed
  total_count
    integer    total historical records
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
