# QueryProjectGroupRole

This API is used to query permissions of a specified user group of a project.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/projects/{{project_id}}/groups/{{group_id}}/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    User group ID
```

## Examples

```bash
hcloud ManageOneSCHCS QueryProjectGroupRole --cli-profile=profileName --project_id=value --group_id=value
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
    "self": " xxx/v3/projects/3a4cd4d559d8492bbe7bd355643f9763/groups/728da352c017480f80b5a96beb15f0e6/roles"
  },
  "roles": [
    {
      "catalog": "BASE",
      "description": "Guest",
      "display_name": "Guest",
      "domain_id": null,
      "id": "13d132b7856945788f6df7eb3ed5c35e",
      "links": {
        "self": " xxx/v3/roles/13d132b7856945788f6df7eb3ed5c35e"
      },
      "name": "readonly",
      "policy": {
        "Statement": [
          {
            "Action": [
              "*:*:Get*",
              "*:*:List*"
            ],
            "Effect": "Allow"
          },
          {
            "Action": [
              "identity:*"
            ],
            "Effect": "Deny"
          }
        ],
        "Version": "1.0"
      },
      "type": "AA"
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
