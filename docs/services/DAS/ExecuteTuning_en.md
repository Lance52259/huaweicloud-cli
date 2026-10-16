# ExecuteTuning

Execute tuning

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/tuning/exe-tuning`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --database_name
    required    string    body    Database name
  --sql_script
    required    string    body    SQL statement for diagnosis
  --node_id
    optional    string    body    Execution Node ID, unique identifier of the instance node
  --node_type
    optional    string    body    Execution Node type
  --schema_name
    optional    string    body    schema name
  --use_default_search_path
    optional    boolean    body    Whether to use search_path as environment variable, available when diagnosing Instance type as postgresql
```

## Examples

1. Run `hcloud DAS ExecuteTuning --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExecuteTuning --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "node_id": "value",
    "node_type": "value",
    "schema_name": "value",
    "sql_script": "value",
    "use_default_search_path": true
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExecuteTuning --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message_id.[N]
    array<string>    List of message id
  status
    boolean    status
  quota_exceeded
    boolean    Whether the creation limit of the diagnostic task has been exceeded
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
