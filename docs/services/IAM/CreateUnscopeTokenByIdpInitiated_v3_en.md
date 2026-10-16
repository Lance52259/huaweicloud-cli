# CreateUnscopeTokenByIdpInitiated

This API is used to obtain an unscoped token through IdP-initiated federated identity authentication.

 Unscoped tokens cannot be used for authentication. A federated user can be authenticated only using a scoped token. For details, see [Obtaining a Scoped Token](https://support.huaweicloud.com/en-us/api-iam/iam_13_0604.html).


 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

 > - This API can be called using the CLI. The client can call this API to obtain a SAML response in IdP-initiated authentication mode and obtain an unscoped token through a browser.

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-FEDERATION/tokens`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Idp-Id
    required    string    header    Identity provider ID.
  --SAMLResponse
    required    string    formData    Response body to be returned if IdP authentication is successful. For details, see [Obtaining an Unscoped Token (IdP Initiated)](https://support.huaweicloud.com/en-us/api-iam/iam_02_0003.html).
```

## Examples

```bash
hcloud IAM CreateUnscopeTokenByIdpInitiated/v3 --cli-profile=profileName --X-Idp-Id=value --SAMLResponse=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  token.issued_at
    string    Time when the token was issued.
  token.expires_at
    string    Time when the token will expire.
  token.methods.[N]
    array<string>    Method for obtaining the token.
  token.user.domain.name
    string    Account name.
  token.user.domain.id
    string    Account ID.
  token.user.id
    string    User ID.
  token.user.name
    string    Username.
  token.user.OS-FEDERATION.groups.[N].id
    string    User group ID.
  token.user.OS-FEDERATION.groups.[N].name
    string    User group name.
  token.user.OS-FEDERATION.identity_provider.id
    string    Identity provider ID.
  token.user.OS-FEDERATION.protocol.id
    string    Protocol ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "token": {
    "expires_at": "2020-02-13T14:21:34.042000Z",
    "issued_at": "2020-02-12T14:21:34.042000Z",
    "methods": [
      "mapped"
    ],
    "user": {
      "OS-FEDERATION": {
        "groups": [
          {
            "id": "06aa22601502cec4a23ac0084a74038f",
            "name": "admin"
          }
        ],
        "identity_provider": {
          "id": "ACME"
        },
        "protocol": {
          "id": "saml"
        }
      },
      "domain": {
        "id": "06ba0970a097acc0f36c0086bb6cfe0",
        "name": "IAMDomain"
      },
      "id": "LdUTYSC7zmJVIic3yaCbLBXDxPAdDxLg",
      "name": "FederationUser"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
