# ListQuotas

This API is used to query tenant quotas.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/quotas`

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
hcloud FunctionGraph ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].quota
    integer    Function quota.
  quotas.resources.[N].used
    integer    Used quota.
  quotas.resources.[N].type
    string    Resource type.
  quotas.resources.[N].unit
    string    Resource unit. For fgs_func_code_size, the unit is MB. In other scenarios, there is no unit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 60,
        "type": "fgs_func_scale_down_timeout",
        "used": 3
      },
      {
        "quota": 100,
        "type": "fgs_func_occurs",
        "used": 22
      },
      {
        "quota": 100,
        "type": "fgs_func_pat_idle_time",
        "used": 22
      },
      {
        "quota": 100,
        "type": "fgs_func_num",
        "used": 22
      },
      {
        "quota": 10240,
        "type": "fgs_func_code_size",
        "unit": "MB",
        "used": 22
      },
      {
        "quota": 512,
        "type": "fgs_workflow_num",
        "used": 22
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
