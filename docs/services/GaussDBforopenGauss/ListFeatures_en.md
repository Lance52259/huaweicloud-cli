# ListFeatures

This API is used to query the advanced features of the current instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/advance-features`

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
```

## Examples

```bash
hcloud GaussDBforopenGauss ListFeatures --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  features.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  features.[N].status
    string    **Definition**:
    Whether the feature is enabled.
    **Constraints**:
    N/A
    **Range**:
    true: enabled  false: disabled
    **Default Value**:
    N/A
  features.[N].description
    string    **Definition**:
    Feature description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  features.[N].type
    string    **Definition**:
    Feature value type.
    **Constraints**:
    N/A
    **Range**:
    integer: integer  string: character string  boolean: boolean value
    **Default Value**:
    N/A
  features.[N].value
    string    **Definition**:
    Feature value.
    **Constraints**:
    N/A
    **Range**:
    on: The feature is enabled.  off: The feature is disabled.
    **Default Value**:
    N/A
  features.[N].range
    string    **Definition**:
    Feature value range.
    **Constraints**:
    N/A
    **Range**:
    on or off: The feature is enabled or disabled.
    **Default Value**:
    N/A
  features.[N].range_description
    string    **Definition**:
    Feature scope description.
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
  "features": [
    {
      "description": "Example",
      "name": "ledger",
      "range": "on|off",
      "range_description": "Example",
      "status": true,
      "type": "boolean",
      "value": true
    },
    {
      "description": "Example",
      "name": "alt",
      "range": "0-3600",
      "range_description": "Example",
      "status": false,
      "type": "integer",
      "value": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
