# CreateTuning

Executing a SQL diagnosis.
This API is used to perform a SQL diagnosis.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/tuning/create-tuning`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --connection_id
    required    string    path    Connection ID
  --database_name
    required    string    body    Database name
  --sql_script
    required    string    body    SQL script
  --node_id
    optional    string    body    Node ID
  --node_type
    optional    string    body    Node type
  --schema_name
    optional    string    body    Schema name
```

## Examples

1. Run `hcloud DAS CreateTuning --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateTuning --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "node_id": "value",
    "node_type": "value",
    "schema_name": "value",
    "sql_script": "value"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateTuning --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message_id.[N]
    array<string>    Diagnosis information ID
  status
    boolean    Status
  quota_exceeded
    boolean    Diagnosing the quota status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message_id": [
    "string"
  ],
  "quota_exceeded": true,
  "status": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
