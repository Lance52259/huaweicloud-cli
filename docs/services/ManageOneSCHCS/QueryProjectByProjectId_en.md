# QueryProjectByProjectId

This API is used to query detailed information about a project based on the project ID.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/projects/{{project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryProjectByProjectId --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project": {
    "description": "",
    "domain_id": "44c0781c83484eb9a4a5d4d233522cea",
    "enabled": true,
    "id": "2e93d63d8d2249f5a4ac5e2c78586a6e",
    "is_domain": false,
    "links": {
      "self": "None/v3/projects/2e93d63d8d2249f5a4ac5e2c78586a6e"
    },
    "name": "MOS",
    "parent_id": "44c0781c83484eb9a4a5d4d233522cea"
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
    "title": "Forbidden"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error": {
    "code": 404,
    "message": "Could not find project: 2809756f748a46e2b92d58d309f67291",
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
