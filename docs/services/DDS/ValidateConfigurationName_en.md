# ValidateConfigurationName

This API is used to check whether a parameter template name is unique.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/name-validation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    query    **Definition**
    The parameter template name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DDS ValidateConfigurationName --cli-profile=profileName --project_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_existed
    boolean    Definition
    Whether a parameter template name already exists.
    Range
    - true: The parameter template name already exists.
    - false: The parameter template name does not exist.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_existed": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
