# ShowLtsConfig

Querying Log Configurations

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/cnad/config/lts`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    optional    string    query    enterprise project id
```

## Examples

```bash
hcloud AAD ShowLtsConfig/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enabled
    boolean    log configuration switch
  lts_id_info.eps_id
    string    enterprise project id
  lts_id_info.region
    string    region
  lts_id_info.lts_group_id
    string    log group id
  lts_id_info.lts_attack_stream_id
    string    log stream id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true,
  "lts_id_info": {
    "eps_id": 0,
    "lts_attack_stream_id": "189f7711-bc57-46ff-a69d-17168d95c970",
    "lts_group_id": "9189f77-bc57-46ff-a69d-17168d95c970",
    "region": "cn-test-1"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
