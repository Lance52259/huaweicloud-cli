# DeleteServiceSpecificCredentialV5

This API is used to delete a service-specific credential.

- Service: IAM (IAM)
- API Version: v5
- Request: `DELETE /v5/users/{{user_id}}/service-specific-credentials/{{credential_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --credential_id
    required    string    path    **Definition**
    ID of a service-specific credential.
    
    **Constraints**
    N/A
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --user_id
    required    string    path    **Definition**
    IAM user ID.
    
    **Constraints**
    The user ID must exist and be valid.
    
    **Range**
    64 bits
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud IAM DeleteServiceSpecificCredentialV5/v5 --cli-profile=profileName --credential_id=value --user_id=value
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
