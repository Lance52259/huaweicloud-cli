# UpdatePackageName

Updating Package's Name

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/cnad/packages/{{package_id}}/name`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --package_id
    required    string    path    package id
  --name
    required    string    body    package name
```

## Examples

```bash
hcloud AAD UpdatePackageName/v1 --cli-profile=profileName --package_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
