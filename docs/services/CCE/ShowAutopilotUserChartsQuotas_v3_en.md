# ShowAutopilotUserChartsQuotas

This API is used to obtain the quota of a user chart.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v2/charts/{{project_id}}/quotas`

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
hcloud CCE ShowAutopilotUserChartsQuotas/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    **Definition**
    Type
    **Constraints**
    N/A
    **Range**
    - **Charts**: The quota type is chart.
    
    **Default Value**
    N/A
  quotas.resources.[N].quota
    integer    **Definition**
    Quota
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  quotas.resources.[N].used
    integer    **Definition**
    Used capacity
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
        "quota": 200,
        "type": "Charts",
        "used": 2
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
