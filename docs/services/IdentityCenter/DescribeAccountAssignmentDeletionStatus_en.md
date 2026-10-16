# DescribeAccountAssignmentDeletionStatus

This API is used to query details about the account authorization deletion status of a specified IAM Identity Center instance based on the request ID. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/account-assignments/deletion-status/{{request_id}}`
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
  --request_id
    required    string    path    Unique ID of a request.
```

## Examples

```bash
hcloud IdentityCenter DescribeAccountAssignmentDeletionStatus --cli-profile=profileName --instance_id=value --request_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_assignment_deletion_status": {
    "created_date": 1677175760379,
    "failure_reason": "",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "principal_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
    "principal_type": "USER",
    "request_id": "9238e6aaaaaaaaaaaaaaaaaaaa4cad92",
    "status": "IN_PROGRESS",
    "target_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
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
