# QueryGroupUsers

This API is used to query users in a user group.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/groups/{{group_id}}/users`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    User group ID
```

## Examples

```bash
hcloud ManageOneSCHCS QueryGroupUsers --cli-profile=profileName --group_id=value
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
    "self": "https://sample.domain.com/v3/groups/00007111583e457389b0d4252643181b/users"
  },
  "users": [
    {
      "description": "adminUserDes",
      "domain_id": "eff15dab8c3f443c81cd405ae2092a38",
      "enabled": true,
      "id": "3b310db5a3eb42eeacdfd81e4a388f66",
      "links": {
        "self": "https://sample.domain.com/v3/users/3b310db5a3eb42eeacdfd81e4a388f66"
      },
      "name": "account15000008203"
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
    "title": "You are not authorized to perform the requested action."
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error": {
    "code": 404,
    "message": "Could not find group: 2809756f748a46e2b92d58d309f67291",
    "title": "Not Found"
  }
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
