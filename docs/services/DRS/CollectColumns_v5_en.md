# CollectColumns

This API is used to collect the column information about a specified database table.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/job/{{job_id}}/columns/collect`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --db_object_infos.[N].db_name
    required    string    body    Database name.
  --db_object_infos.[N].table_name
    required    string    body    Table name.
  --db_object_infos.[N].schema_name
    optional    string    body    Schema name.
  --is_force_refresh
    optional    boolean    body    Whether to obtain the latest column information from the node.
```

## Examples

1. Run `hcloud DRS CollectColumns/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CollectColumns/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_object_infos": [
      {
        "db_name": "value",
        "schema_name": "value",
        "table_name": "value"
      }
    ],
    "is_force_refresh": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CollectColumns/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Query result ID.
  status
    string    Query status.
    pending: being processed.
    failed: failed.
    success: successful.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b",
  "status": "pending"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10030016",
  "error_msg": "Query column info failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
