# AttachManagedPolicyToPermissionSet

This API is used to add a system-defined identity policy to a specified permission set. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/permission-sets/{{permission_set_id}}/attach-managed-policy`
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
    required    string    path    Globally unique ID of a permission set.
  --managed_policy_id
    required    string    body    Unique ID of an IAM system-defined identity policy.
  --managed_policy_name
    optional    string    body    Name of an IAM system-defined identity policy.
```

## Examples

1. Run `hcloud IdentityCenter AttachManagedPolicyToPermissionSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter AttachManagedPolicyToPermissionSet --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "managed_policy_id": "value",
    "managed_policy_name": "value"
  },
  "path": {
    "instance_id": "value",
    "permission_set_id": "value"
  }
}
```

```bash
hcloud IdentityCenter AttachManagedPolicyToPermissionSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
