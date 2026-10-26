# SyncResource

Synchronize all resources from RMS.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/resources/sync`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider
    optional    string    body    Resource
  --type
    optional    string    body    Resource Type
```

## Examples

```bash
hcloud COC SyncResource --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
