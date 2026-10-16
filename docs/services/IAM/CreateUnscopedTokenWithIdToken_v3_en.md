# CreateUnscopedTokenWithIdToken

Obtaining a Token with an OpenID Connect ID Token

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/auth`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --idp_id
    required    string    path    Identity provider ID.
  --protocol_id
    required    string    path    Protocol ID.
```

## Examples

```bash
hcloud IAM CreateUnscopedTokenWithIdToken/v3 --cli-profile=profileName --idp_id=value --protocol_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  token.expires_at
    string    Expiration time.
  token.methods.[N]
    array<string>    Method for obtaining the token. For federated users, the default value of this parameter is mapped.
  token.issued_at
    string    Generation time.
  token.user.OS-FEDERATION.identity_provider.id
    string    Identity provider ID.
  token.user.OS-FEDERATION.protocol.id
    string    Protocol ID.
  token.user.OS-FEDERATION.groups.[N].id
    string    User group ID.
  token.user.OS-FEDERATION.groups.[N].name
    string    User group name.
  token.user.domain.id
    string    Account ID.
  token.user.domain.name
    string    Account name.
  token.user.id
    string    user id
  token.user.name
    string    user name
  token.roles.[N].id
    string    role id
  token.roles.[N].name
    string    name id
  token.catalog.[N].id
    string    Endpoint ID.
  token.catalog.[N].name
    string    Service Name.
  token.catalog.[N].type
    string    Type of the service to which the API belongs.
  token.catalog.[N].endpoints.[N].id
    string    Endpoint ID.
  token.catalog.[N].endpoints.[N].interface
    string    Visibility of the API. The value "public" indicates that the API is available for public access.
  token.catalog.[N].endpoints.[N].region
    string    Region to which the endpoint belongs.
  token.catalog.[N].endpoints.[N].region_id
    string    Region ID.
  token.catalog.[N].endpoints.[N].url
    string    Endpoint URL.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "token": {
    "expires_at": "2018-03-13T03:00:01.168000Z",
    "issued_at": "2018-03-12T03:00:01.168000Z",
    "methods": [
      "mapped"
    ],
    "user": {
      "OS-FEDERATION": {
        "groups": [
          {
            "id": "45a8c8f...",
            "name": "admin"
          }
        ],
        "identity_provider": {
          "id": "idptest"
        },
        "protocol": {
          "id": "oidc"
        }
      },
      "domain": {
        "id": "063bb260a480...",
        "name": "IAMDomain"
      },
      "id": "suvmgvUZc4PaCOEc...",
      "name": "FederationUser"
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": 400,
    "message": "Request parameter 'idp id' is invalid.",
    "title": "Bad Request"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error": {
    "code": 401,
    "message": "The request you have made requires authentication.",
    "title": "Unauthorized"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error": {
    "code": 403,
    "message": "You are not authorized to perform the requested action.",
    "title": "Forbidden"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error": {
    "code": 404,
    "message": "Could not find %(target)s: %(target_id)s.",
    "title": "Not Found"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "error": {
    "code": 500,
    "message": "An unexpected error prevented the server from fulfilling your request.",
    "title": "Internal Server Error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
