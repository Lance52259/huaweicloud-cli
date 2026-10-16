# UpdateLtsConfig

Setting Log Configuration

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/cnad/config/lts`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    query    enterprise project id
  --enabled
    required    boolean    body    log configuration switch
  --lts_id_info.eps_id
    optional    string    body    enterprise project id
  --lts_id_info.lts_attack_stream_id
    optional    string    body    log stream id
  --lts_id_info.lts_group_id
    optional    string    body    log group id
  --lts_id_info.region
    optional    string    body    region
```

## Examples

1. Run `hcloud AAD UpdateLtsConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD UpdateLtsConfig/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enabled": true,
    "lts_id_info": {
      "eps_id": "value",
      "lts_attack_stream_id": "value",
      "lts_group_id": "value",
      "region": "value"
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud AAD UpdateLtsConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
