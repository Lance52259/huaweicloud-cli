# ShowPolicyAndInstanceQuota

This interface is used to query the total quotas and used quotas of AS policies and instances of a specified AS group by group ID.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/quotas/{{scaling_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
```

## Examples

```bash
hcloud AS ShowPolicyAndInstanceQuota --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Specifies the quota type.
    
    scaling_Policy: indicates AS policies.
    scaling_Instance: indicates instances.
  quotas.resources.[N].used
    integer    Specifies the used quota.
  quotas.resources.[N].quota
    integer    Specifies the total quota.
  quotas.resources.[N].max
    integer    Specifies the quota upper limit.
  quotas.resources.[N].min
    integer    Specifies the quota lower limit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 50,
        "quota": 50,
        "type": "scaling_Policy",
        "used": 2
      },
      {
        "max": 1000,
        "quota": 200,
        "type": "scaling_Instance",
        "used": 0
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
