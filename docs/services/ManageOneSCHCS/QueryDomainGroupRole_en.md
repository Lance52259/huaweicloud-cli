# QueryDomainGroupRole

This API is used to query permissions of a user group in a domain.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/domains/{{domain_id}}/groups/{{group_id}}/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    ID of the domain to which a user group belongs
  --group_id
    required    string    path    User group ID
```

## Examples

```bash
hcloud ManageOneSCHCS QueryDomainGroupRole --cli-profile=profileName --domain_id=value --group_id=value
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
    "self": "xxx/v3/domains/d54061ebcb5145dd814f8eb3fe9b7ac0/groups/47d79cabc2cf4c35b13493d919a5bb3d/roles"
  },
  "roles": [
    {
      "catalog": "BASE",
      "description": "Security Administrator",
      "display_name": "Security Administrator",
      "domain_id": null,
      "id": "005cf92cfd364105afaa5df2eec25012",
      "links": {
        "self": "xxx/v3/roles/005cf92cfd364105afaa5df2eec25012"
      },
      "name": "secu_admin",
      "policy": {
        "Statement": [
          {
            "Action": [
              "identity:*"
            ],
            "Effect": "Allow"
          }
        ],
        "Version": "1.0"
      },
      "type": "AX"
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
