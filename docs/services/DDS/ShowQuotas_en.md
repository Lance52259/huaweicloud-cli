# ShowQuotas

This API is used to query the DDS resource quotas of a tenant, including the cluster instance quota, single node instance quota, and replica set instance quota.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/quotas`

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
hcloud DDS ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Indicates the quota resource type. Only the instance type is supported.
  quotas.resources.[N].mode
    string    Indicates the instance type.
    - If the value is Single, the quota information of a single node instance is displayed.
    - If the value is ReplicaSet, the quota information of a replica set instance is displayed.
    - If the value is Sharding, the quota information of a cluster instance is displayed.
  quotas.resources.[N].quota
    integer    Indicates the existing quota.
  quotas.resources.[N].used
    integer    Indicates the number of the used instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "mode": "Sharding",
        "quota": 80,
        "type": "instance",
        "used": 6
      },
      {
        "mode": "ReplicaSet",
        "quota": 80,
        "type": "instance",
        "used": 9
      },
      {
        "mode": "Single",
        "quota": 1000,
        "type": "instance",
        "used": 5
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
