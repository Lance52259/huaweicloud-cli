# DeleteDbObjNew

Delete Database object

- Service: DAS (DAS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/connections/{{connection_id}}/delete-db-obj`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --db_name
    required    string    query    Database name
  --obj_type
    required    string    query    Object type
  --obj_id
    optional    string    query    Object ID
  --obj_name
    optional    string    query    Object name
  --object_sub_type
    optional    string    query    Object subtype
  --schema_name
    optional    string    query    Schema name
  --table_name
    optional    string    query    Table name
```

## Examples

1. Run `hcloud DAS DeleteDbObjNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS DeleteDbObjNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "obj_id": "value",
    "obj_name": "value",
    "obj_type": "value",
    "object_sub_type": "value",
    "schema_name": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud DAS DeleteDbObjNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
