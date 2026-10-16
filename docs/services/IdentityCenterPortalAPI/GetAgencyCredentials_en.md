# GetAgencyCredentials

This API is used to obtain the STS short-term credentials for a specified agency or trust agency assigned to a user.

- Service: IdentityCenterPortalAPI (IdentityCenterPortalAPI)
- API Version: v1
- Request: `GET /v1/credentials`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access-token
    required    string    header    Access token issued through the token creation API.
  --agency_urn
    required    string    query    URN of an agency or trust agency.
  --target_account_id
    required    string    query    Globally unique ID of a target account.
```

## Examples

```bash
hcloud IdentityCenterPortalAPI GetAgencyCredentials --cli-profile=profileName --access-token=value --agency_urn=value --target_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_credentials": {
    "access_key_id": "example-access-key-id",
    "expiration": 1684955360,
    "secret_access_key": "example-secret-access-key",
    "session_token": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
