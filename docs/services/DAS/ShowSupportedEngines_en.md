# ShowSupportedEngines

Query the supported engine types

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/engine/supported`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DAS ShowSupportedEngines --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  all_engine_types.[N]
    array<string>    List of all engineTypes
  supported_engine_types.[N]
    array<string>    List of supported engineTypes
  supported_net_work_types.[N].net_work
    string    Network type
  supported_net_work_types.[N].engine_types.[N]
    array<string>    Engine type
  supported_cloud_dba_types.[N].net_work
    string    Network type
  supported_cloud_dba_types.[N].engine_types.[N]
    array<string>    Engine type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_engine_types": [
    "string"
  ],
  "supported_cloud_dba_types": [
    {
      "engine_types": [
        "string"
      ],
      "net_work": "string"
    }
  ],
  "supported_engine_types": [
    "string"
  ],
  "supported_net_work_types": [
    {
      "engine_types": [
        "string"
      ],
      "net_work": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
