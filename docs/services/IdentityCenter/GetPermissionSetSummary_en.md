# GetPermissionSetSummary

This API is used to query permission set quotas. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/permission-set-summary`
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
```

## Examples

```bash
hcloud IdentityCenter GetPermissionSetSummary --cli-profile=profileName --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permission_sets
    integer    Number of created permission sets.
  permission_sets_quota
    integer    Quota of permission sets.
  permission_policy_count_quota
    integer    Quota of policies that can be bound to a permission set.
  permission_policy_quota
    integer    Quota of identity policies that can be bound to a permission set.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission_policy_count_quota": 20,
  "permission_policy_quota": 10,
  "permission_sets": 50,
  "permission_sets_quota": 20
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
