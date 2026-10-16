# CreateAccountAssignment

This API is used to assign access permissions to a specified permission set and provision it to a principal for a specified account. The principal can be either a user or a group in IAM Identity Center. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/account-assignments/create`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --permission_set_id
    required    string    body    Unique ID of a permission set.
  --principal_id
    required    string    body    Unique ID of a principal (for example, a user or group) in IAM Identity Center.
  --principal_type
    required    string    body    Principal type for which the association is created.
  --target_id
    required    string    body    ID of the target principal to be associated.
  --target_type
    required    string    body    Principal type for which the association is created..
```

## Examples

1. Run `hcloud IdentityCenter CreateAccountAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter CreateAccountAssignment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "permission_set_id": "value",
    "principal_id": "value",
    "principal_type": "value",
    "target_id": "value",
    "target_type": "value"
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter CreateAccountAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_assignment_creation_status": {
    "created_date": 0,
    "failure_reason": "string",
    "permission_set_id": "string",
    "principal_id": "string",
    "principal_type": "USER",
    "request_id": "string",
    "status": "IN_PROGRESS",
    "target_id": "string",
    "target_type": "ACCOUNT"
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
