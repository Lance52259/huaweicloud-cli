# DescribePermissionSet

This API is used to query details about a specified permission set based on the permission set ID. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/permission-sets/{{permission_set_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --permission_set_id
    required    string    path    Globally unique ID of a permission set.
```

## Examples

```bash
hcloud IdentityCenter DescribePermissionSet --cli-profile=profileName --instance_id=value --permission_set_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permission_set
    string    Permission set details.
  permission_set.created_date
    integer    Time when a permission set was created.
  permission_set.description
    string    Description of a permission set.
  permission_set.name
    string    Name of a permission set.
  permission_set.permission_set_id
    string    Unique ID of a permission set.
  permission_set.relay_state
    string    Used to redirect application users for federated authentication.
  permission_set.session_duration
    string    Validity period of an application user session in the ISO 8601 standard.
  permission_set.permission_urn
    string    URN of a permission set.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission_set": {
    "created_date": 1684794344964,
    "description": "Permission set example.",
    "name": "example_0615",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "permission_urn": "IdentityCenter::system:permissionSet:ps-8603aaaaaaaa14bd",
    "relay_state": "",
    "session_duration": "PT4H"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
