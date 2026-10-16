# ListQuotas

This API is used to query the enterprise switch quota of a tenant.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/quotas`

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
hcloud ESW ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    - **Definition**: The quota type.
    - **Constraints**: N/A
    - **Range**: **instance**
    - **Default value**: N/A
  quotas.resources.[N].quota
    integer    - **Definition**: The total quota.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  quotas.resources.[N].used
    integer    - **Definition**: The used quota.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  quotas.resources.[N].min
    integer    - **Definition**: The minimum quota.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  quotas.resources.[N].max
    integer    - **Definition**: The maximum quota.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  request_id
    string    - **Definition**: Unique request ID.
    - **Constraints**: The value is in the UUID format.
    - **Range**: N/A
    - **Default value**: N/A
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
        "quota": 21,
        "type": "instance",
        "used": 6
      }
    ]
  },
  "request_id": "e8592c6d29418fe3358ad2bfc3ad024f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
