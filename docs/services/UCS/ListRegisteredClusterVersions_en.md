# ListRegisteredClusterVersions

This API is used to query the list of cluster versions that are supported by UCS.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/config/registeredclusterversions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud UCS ListRegisteredClusterVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N]
    array<string>    Cluster version list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    "v1.19",
    "v1.20",
    "v1.21",
    "v1.22",
    "v1.23",
    "v1.24",
    "v1.25"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
