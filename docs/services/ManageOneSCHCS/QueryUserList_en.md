# QueryUserList

This API is used to query a user list.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/users`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    optional    integer    query    ID of the domain that a user belongs to.
  --enabled
    optional    boolean    query    Whether a user is enabled. true indicates that the user is enabled. false indicates that the user is disabled. The default value is true.
  --name
    optional    string    query    Username. If the value contains Chinese or special characters, it must be encoded using UrlEncode.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryUserList --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://sample.domain.com/v3/users?domain_id=88b16b6440684467b8825d7d96e154d8\u0026enabled=false"
  },
  "users": [
    {
      "default_project_id": "263fd9",
      "description": "james1234",
      "domain_id": "88b16b6440684467b8825d7d96e154d8",
      "enabled": false,
      "id": "6d8b04e3bf99445b8f76300903e5bf32",
      "links": {
        "self": "https://sample.domain.com/v3/users/6d8b04e3bf99445b8f76300903e5bf32"
      },
      "name": "james1234",
      "password_expires_at": "2016-12-07T00:00:00.000000Z"
    }
  ]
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
### Error response example (HTTP 403)

```json
{
  "error": {
    "code": 403,
    "message": "You are not authorized to perform the requested action: identity:xxxx",
    "title": "Forbidden"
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
