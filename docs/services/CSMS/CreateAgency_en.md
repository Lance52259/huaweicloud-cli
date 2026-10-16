# CreateAgency

Create a service agency. Used to create secret management Service-related agencies and FunctionWorkflow-related agencies.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/csms/agencies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --secret_type
    required    string    body    Secret type.
```

## Examples

```bash
hcloud CSMS CreateAgency --cli-profile=profileName --secret_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  agencies.[N].agency_name
    string    Agency name
  agencies.[N].agency_id
    string    Agency ID
  agencies.[N].error_msg
    string    Exception information, which is returned when an agency fails to be created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agencies": [
    {
      "agency_id": "xxxxxxx",
      "agency_name": "xxxx1"
    },
    {
      "agency_name": "xxxxx2",
      "error_msg": "xxxxxxxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
