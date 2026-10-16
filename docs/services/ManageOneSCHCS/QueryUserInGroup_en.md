# QueryUserInGroup

This API is used to query the information about the user group to which a specified user belongs.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/users/{{user_id}}/groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID
```

## Examples

```bash
hcloud ManageOneSCHCS QueryUserInGroup --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "create_time": 1472888495993,
      "description": "User group that has the permission for all system operations",
      "domain_id": "88b16b6440684467b8825d7d96e154d8",
      "id": "e21c7a1e415c4604927948dc24750716",
      "links": {
        "self": "https://sample.domain.com/v3/groups/e21c7a1e415c4604927948dc24750716"
      },
      "name": "admin"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://sample.domain.com/v3/users/f7cb4876e5174c0885433e280e831c43/groups"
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
    "message": "Could not find user: 2809756f748a46e2b92d58d309f67291",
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
