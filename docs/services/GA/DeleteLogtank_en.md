# DeleteLogtank

This API is used to delete a log.

- Service: GA (GA)
- API Version: v1
- Request: `DELETE /v1/logtanks/{{logtank_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --logtank_id
    required    string    path    Specifies the log ID.
```

## Examples

```bash
hcloud GA DeleteLogtank --cli-profile=profileName --logtank_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
