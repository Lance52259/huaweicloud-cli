# DeleteRedisDisabledCommands

This API is used to delete disabled commands for a GeminiDB Redis instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/redis/instances/{{instance_id}}/disabled-commands`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --disabled_type
    required    string    body    Disabled type.
  --commands.[N]
    optional    array<string>    body    This parameter is transferred when disabled_type is set to command.
  --keys.[N].commands.[N]
    optional    array<string>    body    Command list.
  --keys.[N].db_id
    optional    string    body    Database where a key is located.
  --keys.[N].key
    optional    string    body    Key name.
```

## Examples

1. Run `hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "commands": [
      {}
    ],
    "disabled_type": "value",
    "keys": [
      {
        "commands": [
          {}
        ],
        "db_id": "value",
        "key": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
