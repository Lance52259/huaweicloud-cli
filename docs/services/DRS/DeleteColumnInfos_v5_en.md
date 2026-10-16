# DeleteColumnInfos

This API is used to delete the column information (column mapping and column filtering) of an object.

- Service: DRS (DRS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/job/{{job_id}}/column-info`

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
  --db_ids.[N]
    required    array<string>    body    ID of the database to which the column belongs.
  --schema_ids.[N]
    required    array<string>    body    ID of the schema to which the column belongs.
  --table_ids.[N]
    required    array<string>    body    ID of the table to which the column belongs.
```

## Examples

1. Run `hcloud DRS DeleteColumnInfos/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS DeleteColumnInfos/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_ids": [
      {}
    ],
    "schema_ids": [
      {}
    ],
    "table_ids": [
      {}
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS DeleteColumnInfos/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  delete_result
    boolean    Deletion result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delete_result": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
