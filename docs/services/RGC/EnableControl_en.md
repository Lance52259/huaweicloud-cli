# EnableControl

This API is used to enable a governance policy for an OU in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/governance/controls/enable`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --identifier
    required    string    body    Governance policy ID.
  --target_identifier
    required    string    body    ID of an OU.
  --parameters.[N].key
    optional    string    body    Name of a policy parameter.
  --parameters.[N].value
    optional    object    body    Value of a policy parameter.
```

## Examples

1. Run `hcloud RGC EnableControl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC EnableControl --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "identifier": "value",
    "parameters": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "target_identifier": "value"
  }
}
```

```bash
hcloud RGC EnableControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "control_operate_request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
