# MigrateDomain

This API is used to migrate CSBS or VBS resources to CBR.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/migrates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --all_regions
    required    boolean    body    Whether to trigger migration in other regions
  --reservation
    required    number    body    Default capacity expansion ratio of the vault. The value ranges from 0 to 1.
```

## Examples

```bash
hcloud CBR MigrateDomain --cli-profile=profileName --all_regions=true --reservation=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  {*}
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cn-north-7": "running"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
