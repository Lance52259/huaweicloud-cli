# ShowPrivacyAgreements

This API is used to query whether a user has signed the privacy agreement.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/privacy-agreements`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SMS ShowPrivacyAgreements --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  flag
    boolean    The result of the request to query whether the user has signed the privacy agreement.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flag": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
