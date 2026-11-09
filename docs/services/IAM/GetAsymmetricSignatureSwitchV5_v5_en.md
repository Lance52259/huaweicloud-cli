# GetAsymmetricSignatureSwitchV5

This API is used to obtain the asymmetric signature switch status of an account.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/asymmetric-signature-switch`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud IAM GetAsymmetricSignatureSwitchV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asymmetric_signature.domain_id
    string    Account ID.
  asymmetric_signature.asymmetric_signature_switch
    boolean    Asymmetric signature switch.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asymmetric_signature": {
    "asymmetric_signature_switch": true,
    "domain_id": "xxxxx"
  }
}
```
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
