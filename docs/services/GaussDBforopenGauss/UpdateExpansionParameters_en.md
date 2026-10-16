# UpdateExpansionParameters

This API is used to modify parameters for scale-out optimization.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/expansion-parameters`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --params.{*}
    required    string    body    **Definition**:
    Key-value pair of the parameter name and value.
    **Range**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss UpdateExpansionParameters --cli-profile=profileName --project_id=value --instance_id=value --params.{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  result
    string    **Definition**:
    ID of the task for modifying scale-out optimization parameters.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "result": "a8dbfbe2-8209-4ab9-b29a-8ba8595f0c79"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
