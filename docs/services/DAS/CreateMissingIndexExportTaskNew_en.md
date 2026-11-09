# CreateMissingIndexExportTaskNew

create missing index export task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/missing-index/create-missing-index-export-task`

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
    required    string    body    bucket name
  --collect_time
    required    integer    body    collection time
  --export_type
    required    string    body    export type
  --conditions.[N].field
    optional    string    body    filter field
  --conditions.[N].max_value
    optional    number    body    maximum value
  --conditions.[N].min_value
    optional    number    body    minimum value
  --cur_page
    optional    integer    body    current page
  --object_name
    optional    string    body    table name
  --per_page
    optional    integer    body    page size
  --sort_asc
    optional    boolean    body    whether sorting is ascending
  --sort_field
    optional    string    body    Sort field
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateMissingIndexExportTaskNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateMissingIndexExportTaskNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "obs_xxx",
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
    "object_name": "table_name",
    "per_page": 10,
    "sort_asc": true,
    "sort_field": "table_name"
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
hcloud DAS CreateMissingIndexExportTaskNew --cli-profile=profileName --cli-jsonInput=request.json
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
