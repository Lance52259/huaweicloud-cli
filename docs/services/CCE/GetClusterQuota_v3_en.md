# GetClusterQuota

This API is used to obtain the cluster quotas.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /cce/v1/projects/{{project_id}}/quota`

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
hcloud CCE GetClusterQuota/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    **Definition** 
    Resource type 
    **Constraints** 
    N/A 
    **Range** 
    - **cluster**: a standard or Turbo cluster 
    - **autopilot_cluster**: an Autopilot cluster 
    
    **Default Value** 
    N/A
  quotas.resources.[N].quota
    integer    **Definition** 
    Total quota 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  quotas.resources.[N].used
    integer    **Definition** 
    Used resource quota 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  quotas.resources.[N].unit
    string    **Definition** 
    Unit 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  quotas.resources.[N].min
    integer    **Definition** 
    Minimum quota 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  quotas.resources.[N].max
    integer    **Definition** 
    Maximum quota 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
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
        "quota": 50,
        "type": "cluster",
        "unit": "unit",
        "used": 23
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
