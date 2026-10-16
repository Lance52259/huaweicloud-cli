# ListSqlTemplateDatabases

Query SQL template Database list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/query-sql-tpl-db-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    query    End time, Unix timestamp, in milliseconds
  --instance_id
    required    string    query    Instance ID, unique identifier of the instance
  --start_at
    required    integer    query    Start time, Unix timestamp, in milliseconds
  --asc
    optional    boolean    query    Sort order, true (ascending), false (descending)
  --keyword
    optional    string    query    Keywords
  --node_id
    optional    string    query    Node ID, unique identifier of the instance node
  --operation
    optional    string    query    Operation type, can be combined, separated by commas
  --size
    optional    integer    query    Quantity, default 30
  --sort
    optional    string    query    Sort field
```

## Examples

1. Run `hcloud DAS ListSqlTemplateDatabases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSqlTemplateDatabases --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "end_at": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation": "value",
    "size": 1,
    "sort": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListSqlTemplateDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  db_name_list.[N]
    array<string>    Database list
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
