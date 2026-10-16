# CreateMissingIndexExportTaskNew

create missing index export task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/missing-index/create-missing-index-export-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DAS CreateMissingIndexExportTaskNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateMissingIndexExportTaskNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucket_name": "value",
    "collect_time": 1,
    "conditions": [
      {
        "field": "value",
        "max_value": 1,
        "min_value": 1
      }
    ],
    "cur_page": 1,
    "export_type": "value",
    "object_name": "value",
    "per_page": 1,
    "sort_asc": true,
    "sort_field": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateMissingIndexExportTaskNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
