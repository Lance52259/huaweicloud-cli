# QueryProjectByUserId

This API is used to query information about projects accessible to a specified user.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/users/{{user_id}}/projects`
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
hcloud ManageOneSCHCS QueryProjectByUserId --cli-profile=profileName --user_id=value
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
    "self": "www.example.com/v3/auth/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "398998b5392f4150ad48fe456d6de4f1",
      "enabled": true,
      "id": "9041929bcc6e4bfe85add4e7b96ffdd7",
      "is_domain": false,
      "links": {
        "self": "www.example.com/v3/projects/9041929bcc6e4bfe85add4e7b96ffdd7"
      },
      "name": "region_name",
      "parent_id": "398998b5392f4150ad48fe456d6de4f1"
    },
    {
      "description": "",
      "domain_id": "398998b5392f4150ad48fe456d6de4f1",
      "enabled": true,
      "id": "ee65ca70d3cf43aaa1ea6492ce15f289",
      "is_domain": false,
      "links": {
        "self": "www.example.com/v3/projects/ee65ca70d3cf43aaa1ea6492ce15f289"
      },
      "name": "MOS",
      "parent_id": "398998b5392f4150ad48fe456d6de4f1"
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
