# ShowAutopilotQuotas

This API is used to get CCE resource quotas.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/projects/{{project_id}}/quotas`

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
hcloud CCE ShowAutopilotQuotas/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].quotaKey
    string    **Definition**
    Resource type
    **Constraints**
    N/A
    **Range**
    - **cluster**: cluster quota
    
    **Default Value**
    N/A
  quotas.[N].quotaLimit
    integer    **Definition**
    Resource quota
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  quotas.[N].used
    integer    **Definition**
    Number of created resources
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  quotas.[N].unit
    string    **Definition**
    Resource unit
    **Constraints**
    N/A
    **Range**
    - **count**
    
    **Default Value**
    N/A
  quotas.[N].regionId
    string    **Definition**
    Region ID. This parameter is not returned if not involved.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  quotas.[N].availabilityZoneId
    string    **Definition**
    AZ ID. This parameter is not returned if not involved.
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
  "quotas": [
    {
      "quotaKey": "autopilot_cluster",
      "quotaLimit": 20,
      "regionId": "cn-north-7",
      "unit": "count",
      "used": 13
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
