# QueryRoleById

This API is used to query permission details.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/roles/{{role_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --role_id
    required    string    path    Role ID
```

## Examples

```bash
hcloud ManageOneSCHCS QueryRoleById --cli-profile=profileName --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "role": {
    "catalog": "BASE",
    "description": "Tenant Guest",
    "display_name": "Tenant Guest",
    "domain_id": null,
    "id": "19bb93eec4ca4f08aefdc02da76d8f3c",
    "links": {
      "self": "xxx/v3/roles/19bb93eec4ca4f08aefdc02da76d8f3c"
    },
    "name": "readonly",
    "policy": {
      "Statement": [
        {
          "Action": [
            "::Get",
            "::List"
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
    "message": "Could not find role: 2809756f748a46e2b92d58d309f67291",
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
