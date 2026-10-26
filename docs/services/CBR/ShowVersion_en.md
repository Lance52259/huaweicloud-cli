# ShowVersion

This API is used to query the version information of a specified API.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /{{api_version}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --api_version
    required    string    path    Target API version to query.
    The value can be: v3.
```

## Examples

```bash
hcloud CBR ShowVersion --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
