# Add

Add

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/task/add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    body    end time (Unix timestamp), unit: milliseconds
  --instance_id
    required    string    body    Instance ID
  --start_at
    required    integer    body    start time (Unix timestamp), unit: milliseconds
  --db_list
    optional    string    body    database, can be combined, separated by commas
  --keyword
    optional    string    body    keyword, can be combined, separated by commas
  --node_id
    optional    string    body    Node ID
  --operation_list
    optional    string    body    operation type, can be combined, separated by commas
  --sql_template_ids
    optional    string    body    SQL template ID, can be combined, separated by commas
  --status_list
    optional    string    body    execution status, can be combined, separated by commas (0: success, 1: failure)
  --thread_id_list
    optional    string    body    thread ID, can be combined, separated by commas
  --trx_id_list
    optional    string    body    transaction ID, can be combined, separated by commas
  --user_list
    optional    string    body    username, can be combined, separated by commas
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS Add --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS Add --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_list": "value",
    "end_at": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation_list": "value",
    "sql_template_ids": "value",
    "start_at": 1,
    "status_list": "value",
    "thread_id_list": "value",
    "trx_id_list": "value",
    "user_list": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS Add --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
