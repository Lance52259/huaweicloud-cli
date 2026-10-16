# ShowExpansionParameters

This API is used to query the parameter setting template for scale-out optimization.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/expansion-parameters`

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
hcloud GaussDBforopenGauss ShowExpansionParameters --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  expansion_parameters.[N].name
    string    **Definition**:
    Parameter information.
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
    - true：A reboot is required.
    - false：A reboot is not required.
  expansion_parameters.[N].value_range
    string    **Definition**:
    Parameter value range.
    **Range**:
    N/A
  expansion_parameters.[N].type
    string    **Definition**:
    Parameter type.
    **Range**:
    - integer：integer
    - boolean：Boolean
    - string：character string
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
      "description": "Timeout interval for redistributing session-level locks, in milliseconds.",
      "name": "lockwait_timeout",
      "restart_required": false,
      "type": "integer",
      "value": "",
      "value_range": "1-1200000"
    },
    {
      "description": "Whether the redistribution lock interval redistribution uses the write error mode.",
      "name": "write_error_mode",
      "restart_required": false,
      "type": "boolean",
      "value": "",
      "value_range": "true|false"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
