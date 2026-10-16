# ShowQuotas

This API is used to query a resource quota and the used amount. The current resource refers to alarm rules only.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/quotas`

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
hcloud CES ShowQuotas/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    **Definition**
    Quota type.
    **Range**
    The value can be:
    - **alarm**: alarm rule
  quotas.resources.[N].used
    integer    **Definition**
    Used amount of the quota.
    **Range**
    N/A
  quotas.resources.[N].unit
    string    **Definition**
    Unit.
    **Range**
    0 to 32 characters
  quotas.resources.[N].quota
    integer    **Definition**
    Total quotas.
    **Range**
    N/A
  quotas.resources.[N].min
    integer    **Definition**
    Minimum value.
    **Range**
    N/A
  quotas.resources.[N].max
    integer    **Definition**
    Maximum value.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 1000,
        "type": "alarm",
        "unit": "",
        "used": 10
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
