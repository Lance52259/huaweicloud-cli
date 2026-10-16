# ShowQuota

This API is used to obtain UCS quota information.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/maintenance/quota/{{domainid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domainid
    required    string    path    Domain ID
```

## Examples

```bash
hcloud UCS ShowQuota --cli-profile=profileName --domainid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Quota type. Options:
    - **cluster**: cluster quota
    - **clustergroup**: fleet quota
    - **rule**: rule quota
    - **federation**: federation quota
  quotas.resources.[N].quota
    string    Total quota
  quotas.resources.[N].used
    string    Used quota
  quotas.resources.[N].unit
    string    Unit
  quotas.resources.[N].min
    string    Minimum value
  quotas.resources.[N].max
    string    Maximum value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 100,
        "min": 20,
        "quota": 75,
        "type": "cluster",
        "unit": "",
        "used": 8
      },
      {
        "max": 100,
        "min": 20,
        "quota": 50,
        "type": "clustergroup",
        "unit": "",
        "used": 2
      },
      {
        "max": 100,
        "min": 20,
        "quota": 50,
        "type": "rule",
        "unit": "",
        "used": 1
      },
      {
        "max": 50,
        "min": 1,
        "quota": 10,
        "type": "federation",
        "unit": "",
        "used": 1
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
