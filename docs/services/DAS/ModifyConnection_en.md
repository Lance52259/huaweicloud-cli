# ModifyConnection

modify instance connection

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --is_save_password
    required    boolean    body    whether to save password
  --password
    required    string    body    password
  --username
    required    string    body    username
  --database_name
    optional    string    body    Database name
  --node_ids.[N]
    optional    array<string>    body    node ID list
  --port
    optional    integer    body    port
  --remarks
    optional    string    body    remark
  --sql_record_flag
    optional    boolean    body    SQL record switch
```

## Examples

1. Run `hcloud DAS ModifyConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ModifyConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "is_save_password": true,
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
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ModifyConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
