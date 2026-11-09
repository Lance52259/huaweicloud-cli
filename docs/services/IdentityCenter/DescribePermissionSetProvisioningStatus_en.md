# DescribePermissionSetProvisioningStatus

This API is used to query details about the pre-assignment status of a permission set based on the request ID. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/permission-sets/provisioning-status/{{request_id}}`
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
  --request_id
    required    string    path    Unique ID of a request.
```

## Examples

```bash
hcloud IdentityCenter DescribePermissionSetProvisioningStatus --cli-profile=profileName --instance_id=value --request_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permission_set_provisioning_status
    string    Authorization details about a permission set.
  permission_set_provisioning_status.account_id
    string    Unique ID of a specified account.
  permission_set_provisioning_status.created_date
    string    Date when a permission set was created.
  permission_set_provisioning_status.failure_reason
    string    Failure cause.
  permission_set_provisioning_status.permission_set_id
    string    Unique ID of a permission set.
  permission_set_provisioning_status.request_id
    string    Unique ID of a request.
  permission_set_provisioning_status.status
    string    Authorization status of a permission set.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission_set_provisioning_status": {
    "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
    "created_date": "1677175760379",
    "failure_reason": "",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "request_id": "a1177591c8c7c49238e60563d34cad92",
    "status": "SUCCEEDED"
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
