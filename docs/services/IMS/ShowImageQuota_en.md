# ShowImageQuota

This extension API is used to query the quota of private images of a tenant in the current region.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v1/cloudimages/quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IMS ShowImageQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Specifies the type of the resource to be queried.
  quotas.resources.[N].used
    integer    Specifies the used quota.
  quotas.resources.[N].quota
    integer    Specifies the total quota.
  quotas.resources.[N].min
    integer    Specifies the minimum quota.
  quotas.resources.[N].max
    integer    Specifies the maximum quota.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1000,
        "min": 1,
        "quota": 20,
        "type": "image",
        "used": 0
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
