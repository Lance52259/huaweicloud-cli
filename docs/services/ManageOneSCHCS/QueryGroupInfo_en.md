# QueryGroupInfo

This API is used to query detailed information about a user group.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/groups/{{group_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    User group ID
  --name
    required    string    query    User group ID
```

## Examples

```bash
hcloud ManageOneSCHCS QueryGroupInfo --cli-profile=profileName --group_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group": {
    "create_time": 1494943784468,
    "description": "Contract developers",
    "domain_id": "d54061ebcb5145dd814f8eb3fe9b7ac0",
    "id": "ab9f261180d746ef8624beb5ae39b5aa",
    "links": {
      "self": "https://sample.domain.com/v3/groups/ab9f261180d746ef8624beb5ae39b5aa"
    },
    "name": "abcdef"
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
    "message": "You are not authorized to perform the requested action: identity:list_agencies",
    "title": "Forbidden"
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
