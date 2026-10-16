# ListAgencyInfos

This API is used to query agency permission details.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/agency/{{agency_name}}`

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
  --agency_name
    required    string    path    **Definition**:
    Agency name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ListAgencyInfos --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  is_existed
    boolean    **Definition**:
    Whether an agency exists.
    **Constraints**:
    N/A
    **Range**:
    true: It exists.  false: It does not exist.
    **Default Value**:
    N/A
  roles.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].description
    string    **Definition**:
    Policy description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_existed": true,
  "name": "RDSAccessProjectResource",
  "roles": [
    {
      "description": "Example",
      "name": "RDSManager"
    },
    {
      "description": "Example",
      "name": "Tenant Administrator"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
