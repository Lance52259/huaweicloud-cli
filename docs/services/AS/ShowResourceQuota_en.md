# ShowResourceQuota

This API is used to query the total quotas and used quotas of AS groups, AS configurations, bandwidth scaling policies, AS policies, and instances for a specified tenant.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/quotas`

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
hcloud AS ShowResourceQuota --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Specifies the quota type.
    
    scaling_Group: AS group quota
    scaling_Config: AS configuration quota
    scaling_Policy: AS policy quota
    scaling_Instance: instance quota
    bandwidth_scaling_policy: bandwidth scaling policy quota
  quotas.resources.[N].used
    integer    Specifies the used amount of the quota.When type is set to scaling_Policy or scaling_Instance, this parameter is reserved, and the system returns -1 as the parameter value. You can query the used quota of AS policies and AS instances in a specified AS group.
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
        "quota": 25,
        "type": "scaling_Group",
        "used": 2
      },
      {
        "max": 200,
        "quota": 100,
        "type": "scaling_Config",
        "used": 3
      },
      {
        "max": 50,
        "quota": 50,
        "type": "scaling_Policy",
        "used": -1
      },
      {
        "max": 1000,
        "quota": 200,
        "type": "scaling_Instance",
        "used": -1
      },
      {
        "max": 100,
        "quota": 10,
        "type": "bandwidth_scaling_policy",
        "used": 1
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
