# ShowQuotaOfTenant

This API is used to query the default instance quota and total memory quota of a tenant and the maximum and minimum quotas a tenant can apply for. Different tenants have different quotas in different regions.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DCS ShowQuotaOfTenant --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].unit
    string    Resource unit.
     - When **type** is set to **instance**, no value is returned.
     - When **type** is set to **ram**, **GB** is returned.
  quotas.resources.[N].min
    integer    - Minimum limit of instance quota when **type** is set to **instance**.
     - Minimum limit of memory quota when **type** is set to **ram**.
  quotas.resources.[N].max
    integer    - Maximum limit of instance quota when **type** is set to **instance**.
     - Maximum limit of memory quota when **type** is set to **ram**.
  quotas.resources.[N].quota
    integer    Maximum number of instances that can be created and maximum allowed total memory.
  quotas.resources.[N].used
    integer    Number of created instances and used memory.
  quotas.resources.[N].type
    string    The value can be **instance** or **ram**.
     - **instances**: instance quota
     - **ram**: memory quota
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 10,
        "min": 1,
        "quota": 10,
        "type": "instance",
        "unit": {},
        "used": 3
      },
      {
        "max": 800,
        "min": 1,
        "quota": 800,
        "type": "ram",
        "unit": "GB",
        "used": 22
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
