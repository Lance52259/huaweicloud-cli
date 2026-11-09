# CreateIndexUsageExportTaskNew

Create index usage export task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/index-usage/create-index-usage-export-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --bucket_name
    required    string    body    Bucket name
  --collect_time
    required    integer    body    Collect time
  --export_type
    required    string    body    Export type, missingindex or missingindexscript
  --conditions.[N].field
    optional    string    body    field column
  --conditions.[N].max_value
    optional    number    body    max value
  --conditions.[N].min_value
    optional    number    body    min value
  --cur_page
    optional    integer    body    Current page
  --object_name
    optional    string    body    Table name
  --per_page
    optional    integer    body    Page size
  --sort_asc
    optional    boolean    body    sort asc
  --sort_field
    optional    string    body    Sort field
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateIndexUsageExportTaskNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateIndexUsageExportTaskNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "obs-xxx",
    "collect_time": 1764145334687,
    "conditions": [
      {
        "field": "string",
        "max_value": 0,
        "min_value": 0
      }
    ],
    "cur_page": 1,
    "export_type": "missingindexscript",
    "object_name": "obs-xxx",
    "per_page": 10,
    "sort_asc": true,
    "sort_field": ""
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
hcloud DAS CreateIndexUsageExportTaskNew --cli-profile=profileName --cli-jsonInput=request.json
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
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
