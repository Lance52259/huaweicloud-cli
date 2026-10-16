# SetLogLtsConfigs

This API is used to add log config.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/{{engine}}/instances/logs/lts-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --engine
    required    string    path    Engine type.
  --log_configs.[N].instance_id
    required    string    body    Instance ID.
  --log_configs.[N].log_type
    required    string    body    log type
  --log_configs.[N].lts_group_id
    required    string    body    lts_group_id
  --log_configs.[N].lts_stream_id
    required    string    body    lts_stream_id
```

## Examples

1. Run `hcloud RDS SetLogLtsConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetLogLtsConfigs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "log_configs": [
      {
        "instance_id": "value",
        "log_type": "value",
        "lts_group_id": "value",
        "lts_stream_id": "value"
      }
    ]
  },
  "path": {
    "engine": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetLogLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
