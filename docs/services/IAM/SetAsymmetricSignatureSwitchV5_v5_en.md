# SetAsymmetricSignatureSwitchV5

This API is used to enable or disable the asymmetric signature for an account.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/asymmetric-signature-switch`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --asymmetric_signature.asymmetric_signature_switch
    required    boolean    body    Asymmetric signature switch.
```

## Examples

```bash
hcloud IAM SetAsymmetricSignatureSwitchV5/v5 --cli-profile=profileName --asymmetric_signature.asymmetric_signature_switch=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
