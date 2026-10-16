# SaveAsParameterConfigTemplate

Instance parameter group saved as a parameter group template.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/{{config_id}}/save`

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
  --config_id
    required    string    path    Parameter Template ID.
  --description
    optional    string    body    Description of saving parameter group template.
  --name
    optional    string    body    Name of the parameter group template saved.
```

## Examples

1. Run `hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  config_id
    string    Parameter group template ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_id": "555a65f55388407b82dee93829667052pr14"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
