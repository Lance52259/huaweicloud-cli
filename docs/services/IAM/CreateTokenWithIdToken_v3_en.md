# CreateTokenWithIdToken

Obtaining a Token with an OpenID Connect ID Token

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-AUTH/id-token/tokens`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Idp-Id
    required    string    header    Identity provider ID.
  --auth.id_token.id
    required    string    body    ID token.
  --auth.scope.domain.id
    optional    string    body    Domain ID or project ID. Specify either this parameter or the name parameter.
  --auth.scope.domain.name
    optional    string    body    Domain name or project name. Specify either this parameter or the id parameter.
  --auth.scope.project.id
    optional    string    body    Domain ID or project ID. Specify either this parameter or the name parameter.
  --auth.scope.project.name
    optional    string    body    Domain name or project name. Specify either this parameter or the id parameter.
```

## Examples

1. Run `hcloud IAM CreateTokenWithIdToken/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateTokenWithIdToken/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth": {
      "id_token": {
        "id": "value"
      },
      "scope": {
        "domain": {
          "id": "value",
          "name": "value"
        },
        "project": {
          "id": "value",
          "name": "value"
        }
      }
    }
  }
}
```

```bash
hcloud IAM CreateTokenWithIdToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  token.domain.id
    string    Account ID.
  token.domain.name
    string    Account name.
  token.project.domain.id
    string    Account ID.
  token.project.domain.name
    string    Account name.
  token.project.id
    string    project id
  token.project.name
    string    project name
  token.roles.[N].id
    string    role id
  token.roles.[N].name
    string    name id
  token.catalog.[N].id
    string    Endpoint ID.
  token.catalog.[N].interface
    string    Visibility of the API. The value "public" indicates that the API is available for public access.
  token.catalog.[N].region
    string    Region to which the endpoint belongs.
  token.catalog.[N].region_id
    string    Region ID.
  token.catalog.[N].url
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
  "error_code": "IAM.0011",
  "error_msg": "Request body is invalid."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
