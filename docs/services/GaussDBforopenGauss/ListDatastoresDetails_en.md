# ListDatastoresDetails

This API is used to query DB engines.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/datastores`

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
hcloud GaussDBforopenGauss ListDatastoresDetails --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastores.[N].supported_versions.[N]
    array<string>    **Definition**:
    List of engine versions supported by the deployment form.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  datastores.[N].instance_mode
    string    **Definition**:
    Instance mode.
    **Constraints**:
    N/A
    **Range**:
    basic: basic edition  enterprise: enterprise edition
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastores": [
    {
      "instance_mode": "independent",
      "supported_versions": [
        "V2.0-2.0",
        "V2.0-2.3",
        "V2.0-2.6",
        "V2.0-2.9"
      ]
    },
    {
      "instance_mode": "ha",
      "supported_versions": [
        "V2.0-2.0",
        "V2.0-2.3",
        "V2.0-2.6",
        "V2.0-2.9"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
