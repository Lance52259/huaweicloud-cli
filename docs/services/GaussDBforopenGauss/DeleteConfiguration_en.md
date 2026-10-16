# DeleteConfiguration

This API is used to delete a parameter template.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/configurations/{{config_id}}`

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
    required    string    path    **Definition**:
    Parameter template ID.  Obtain the parameter template ID by referring to [Obtaining Parameter Templates](#EN-US_TOPIC_0000001977546618).
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss DeleteConfiguration --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
