# TokenIsUseful

This API is used to verify the validity of a specified token. If the token is valid, details about the token are returned.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/auth/tokens`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Subject-Token
    required    string    header    Token to be verified The token and X-Auth-Token belong to the same tenant.
  --nocatalog
    optional    string    query    catalog is not displayed in the token.
```

## Examples

```bash
hcloud ManageOneSCHCS TokenIsUseful --cli-profile=profileName --X-Subject-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "token": {
    "domain": {
      "id": "default",
      "name": "Default"
    },
    "expires_at": "2015-11-09T01:42:57.527363Z",
    "issued_at": "2015-11-09T00:42:57.527404Z",
    "methods": [
      "password"
    ],
    "roles": [
      {
        "id": "roleid1",
        "name": "role1"
      },
      {
        "id": "roleid2",
        "name": "role2"
      }
    ],
    "user": {
      "domain": {
        "id": "default",
        "name": "Default"
      },
      "id": "ee4dfb6e5540447cb3741905149d9b6e",
      "name": "admin"
    }
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_msg": "404 Route Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
