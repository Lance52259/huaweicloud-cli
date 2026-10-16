# ListSchemaNames

Get schema name list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/schema/clouddba-get-schema-name-list`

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
  --is_with_all_user
    optional    string    query    Whether to include all Users
  --node_id
    optional    string    query    Node ID
  --node_type
    optional    string    query    Node type
  --obj_type
    optional    string    query    Object type
```

## Examples

1. Run `hcloud DAS ListSchemaNames --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSchemaNames --skeleton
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
    "is_with_all_user": "value",
    "node_id": "value",
    "node_type": "value",
    "obj_type": "value"
  }
}
```

```bash
hcloud DAS ListSchemaNames --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].schema_name
    string    schema name
  total
    integer    List size
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
