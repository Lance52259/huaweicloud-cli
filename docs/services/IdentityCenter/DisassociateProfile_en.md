# DisassociateProfile

This API is used to disassociate all account authorizations from a user or group. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/disassociate-profile`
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
  --accessor_type
    required    string    body    Type of the principal (a user or a group) to be disassociated.
  --id
    required    string    body    Unique ID of a user or a group.
  --identity_store_id
    required    string    body    Globally unique ID of the identity source associated with an IAM Identity Center instance.
```

## Examples

1. Run `hcloud IdentityCenter DisassociateProfile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter DisassociateProfile --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accessor_type": "value",
    "id": "value",
    "identity_store_id": "value"
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter DisassociateProfile --cli-profile=profileName --cli-jsonInput=request.json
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
