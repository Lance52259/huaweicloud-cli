# AddFullSqlTask

Creating a Full SQL Detail Parsing Task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/full-sql/add-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    datastore type
  --end_at
    required    integer    body    End time (Unix timestamp), in milliseconds.
  --start_at
    required    integer    body    Start time (Unix timestamp), in milliseconds.
  --db_list.[N]
    optional    array<string>    body    Database List. The maximum size is 20.
  --keyword_list.[N]
    optional    array<string>    body    Keyword list. The maximum size is 20.
  --node_id
    optional    string    body    Node ID. If this parameter is set, create a node dimension task.
  --operation_list.[N]
    optional    array<string>    body    Operation type list. The maximum size is 20.
  --status_list.[N]
    optional    array<string>    body    Execution status list. The value 0 indicates success, and the value 1 indicates failure. The maximum size is 20.
  --thread_id_list.[N]
    optional    array<string>    body    Thread ID list. The maximum size is 20.
  --user_list.[N]
    optional    array<string>    body    Indicates the user name list. The maximum size is 20.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS AddFullSqlTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS AddFullSqlTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore_type": "mysql",
    "db_list": [
      {}
    ],
    "end_at": 1742819500000,
    "keyword_list": [
      {}
    ],
    "node_id": "09ab88b8a12340569ac056af284011d9no01",
    "operation_list": [
      {}
    ],
    "start_at": 1742815900000,
    "status_list": [
      {}
    ],
    "thread_id_list": [
      {}
    ],
    "user_list": [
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
hcloud DAS AddFullSqlTask --cli-profile=profileName --cli-jsonInput=request.json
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
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
