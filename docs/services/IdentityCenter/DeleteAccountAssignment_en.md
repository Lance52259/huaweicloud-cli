# DeleteAccountAssignment

This API is used to remove a principal's access from a specified permission set provisioned to a specified account. The principal can be either a user or a group in IAM Identity Center. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/account-assignments/delete`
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
    required    string    body    Unique ID of a permission set.
  --principal_id
    required    string    body    Unique ID of a principal (for example, a user or group) in IAM Identity Center.
  --principal_type
    required    string    body    Principal type.
  --target_id
    required    string    body    ID of the target account.
  --target_type
    required    string    body    Target type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter DeleteAccountAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter DeleteAccountAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter DeleteAccountAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_assignment_deletion_status": {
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
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
