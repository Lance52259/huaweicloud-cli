# ShowRedistributionParameters

This API is used to query the parameter setting template for data redistribution.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redistribution-parameters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowRedistributionParameters --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  expansion_parameters.[N].name
    string    **Definition**:
    Parameter name.
    **Range**:
    N/A
  expansion_parameters.[N].value
    string    **Definition**:
    Parameter value.
    **Range**:
    N/A
  expansion_parameters.[N].restart_required
    boolean    **Definition**:
    Whether a reboot is required after the parameter modification.
    **Range**:
    - true：A reboot is required。
    - false：A reboot is not required。
  expansion_parameters.[N].value_range
    string    **Definition**:
    Parameter value range.
    **Range**:
    N/A
  expansion_parameters.[N].type
    string    **Definition**:
    Parameter type.
    **Range**:
    - integer：integer。
    - boolean：Boolean。
    - string：character string。
  expansion_parameters.[N].description
    string    **Definition**:
    Parameter description.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "expansion_parameters": [
    {
      "description": "Concurrent redistribution count, effective before expansion.",
      "name": "redis_parallel_jobs",
      "restart_required": false,
      "type": "integer",
      "value": "",
      "value_range": "1-8"
    },
    {
      "description": "Concurrency of parallel index creation for multi-table expansion in redistribution group. Unit:number.",
      "name": "redis_resource_level",
      "restart_required": false,
      "type": "string",
      "value": "",
      "value_range": "l|m|h|f"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
