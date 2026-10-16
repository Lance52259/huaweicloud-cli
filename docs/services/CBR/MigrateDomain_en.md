# MigrateDomain

This API is used to migrate CSBS or VBS resources to CBR.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/migrates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
