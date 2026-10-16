# CreateInstanceConnection

This API is used to create an instance connection.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/create-connection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --engine_type
    required    string    body    DB engine type
  --is_save_password
    required    boolean    body    Whether to store a password
  --network_type
    required    string    body    Network type
  --password
    required    string    body    Password
  --username
    required    string    body    Username
  --database_name
    optional    string    body    Database name
  --node_ids.[N]
    optional    array<string>    body    Node ID
  --port
    optional    integer    body    Port
  --remarks
    optional    string    body    Remarks
  --sql_record_flag
    optional    boolean    body    SQL record switch
```

## Examples

1. Run `hcloud DAS CreateInstanceConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateInstanceConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "engine_type": "value",
    "is_save_password": true,
    "network_type": "value",
    "node_ids": [
      {}
    ],
    "password": "value",
    "port": 1,
    "remarks": "value",
    "sql_record_flag": true,
    "username": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateInstanceConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connection_id
    string    Connection ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_id": "99af0766-c3f4-4e4e-a95e-14a1b070188e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
