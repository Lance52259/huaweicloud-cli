# ExecuteTestConnectionNew

Test Database instance connection

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/test-connection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    body    Connection ID
  --engine_type
    required    string    body    Database engine type
  --instance_id
    required    string    body    Instance ID, unique identifier of the instance
  --network_type
    required    string    body    Database source type
  --password
    required    string    body    Password
  --username
    required    string    body    Username
  --database_name
    optional    string    body    Database name
  --node_ids.[N]
    optional    array<string>    body    Node ID List
  --port
    optional    integer    body    Port, value range [1,65536]
```

## Examples

1. Run `hcloud DAS ExecuteTestConnectionNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExecuteTestConnectionNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "connection_id": "value",
    "database_name": "value",
    "engine_type": "value",
    "instance_id": "value",
    "network_type": "value",
    "node_ids": [
      {}
    ],
    "password": "value",
    "port": 1,
    "username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExecuteTestConnectionNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
