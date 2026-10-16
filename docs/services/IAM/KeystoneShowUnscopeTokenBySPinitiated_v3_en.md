# KeystoneShowUnscopeTokenBySPinitiated

This API is used to obtain an unscoped token through SP-initiated federated identity authentication.

 Unscoped tokens cannot be used for authentication. A federated user can be authenticated only using a scoped token. For details, see [Obtaining a Scoped Token](https://support.huaweicloud.com/en-us/api-iam/iam_13_0604.html).

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

 > - This API can be used to obtain a token through web SSO or ECP. Set the request header parameters accordingly. For details, see the description of request header parameters.

 > - Instead of calling this API, you are advised to use OpenStackClient to obtain a token.

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/auth`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --PAOS
    optional    string    header    - This parameter is not required when you obtain a token in web SSO mode.
     - Set this parameter to urn:oasis:names:tc:SAML:2.0:profiles:SSO:ecp when you obtain a token using ECP.
  --idp_id
    required    string    path    Identity provider ID.
  --protocol_id
    required    string    path    Protocol ID.
```

## Examples

```bash
hcloud IAM KeystoneShowUnscopeTokenBySPinitiated/v3 --cli-profile=profileName --idp_id=value --protocol_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  token.methods.[N]
    array<string>    Method for obtaining the token.
  token.expires_at
    string    Time when the token will expire.
  token.catalog.[N].type
    string    Type of the service to which the API belongs.
  token.catalog.[N].id
    string    Service ID.
  token.catalog.[N].name
    string    Service name.
  token.catalog.[N].endpoints.[N].url
    string    Endpoint URL.
  token.catalog.[N].endpoints.[N].region
    string    Region to which the endpoint belongs.
  token.catalog.[N].endpoints.[N].region_id
    string    Region ID.
  token.catalog.[N].endpoints.[N].interface
    string    Visibility of the API. The value "public" indicates that the API is available for public access.
  token.catalog.[N].endpoints.[N].id
    string    Endpoint ID.
  token.domain.name
    string    Account name.
  token.domain.id
    string    Account ID.
  token.project.name
    string    Project name.
  token.project.id
    string    Project ID.
  token.project.domain.name
    string    Account name.
  token.project.domain.id
    string    Account ID.
  token.roles.[N].name
    string    Permission name.
  token.roles.[N].id
    string    Permission ID. The default value is 0, which does not correspond to any permission.
  token.user.domain.name
    string    Account name.
  token.user.domain.id
    string    Account ID.
  token.user.OS-FEDERATION.groups.[N].id
    string    User group ID.
  token.user.OS-FEDERATION.groups.[N].name
    string    User group name.
  token.user.OS-FEDERATION.identity_provider.id
    string    Identity provider ID.
  token.user.OS-FEDERATION.protocol.id
    string    Protocol ID.
  token.user.id
    string    User ID.
  token.user.name
    string    Username.
  token.user.password_expires_at
    string    UTC time when the password will expire. If this parameter is empty, it indicates that the password has unlimited validity.
  token.issued_at
    string    Time when the token was issued.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "token": {
    "catalog": [],
    "expires_at": "2020-02-13T15:13:52.166000Z",
    "issued_at": "2020-02-12T15:13:52.166000Z",
    "methods": [
      "mapped"
    ],
    "roles": [],
    "user": {
      "OS-FEDERATION": {
        "groups": [],
        "identity_provider": {
          "id": "ACME"
        },
        "protocol": {
          "id": "saml"
        }
      },
      "domain": {
        "id": "06aa2260a480cecc0f36c0086bb6cfe0",
        "name": "IAMDomain"
      },
      "id": "LdQTDSC7zmJVIic3yaCbLBXDxPAdDxLg",
      "name": "FederationUser"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
