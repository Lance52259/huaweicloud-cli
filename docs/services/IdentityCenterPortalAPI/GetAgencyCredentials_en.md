# GetAgencyCredentials

This API is used to obtain the STS short-term credentials for a specified agency or trust agency assigned to a user.

- Service: IdentityCenterPortalAPI (IdentityCenterPortalAPI)
- API Version: v1
- Request: `GET /v1/credentials`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  agency_credentials
    string    Credential of a specified agency or trust agency assigned to a user.
  agency_credentials.access_key_id
    string    ID of a temporary security credential.
  agency_credentials.expiration
    integer    Expiration time of the temporary security credential.
  agency_credentials.secret_access_key
    string    Secret key used to sign requests.
  agency_credentials.session_token
    string    Temporary credential token.
```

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
