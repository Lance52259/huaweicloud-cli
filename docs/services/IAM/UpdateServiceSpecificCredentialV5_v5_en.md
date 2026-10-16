# UpdateServiceSpecificCredentialV5

This API is used to update the status or description of a service-specific credential.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/users/{{user_id}}/service-specific-credentials/{{credential_id}}`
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
  --description
    optional    string    body    **Definition**
    Description of the credential to be set. Specify either **status** or **description**.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 0 to 255 characters and must comply with the regular expression ^[^@#%&<>\\\$\^\*]*$.
    
    **Default Value**
    N/A
  --status
    optional    string    body    **Definition**
    Credential status. You cannot manually set the status to **expired**. (The system automatically sets the status to **expired** when a credential expires.) Specify either **status** or **description**.
    
    **Constraints**
    N/A
    
    **Range**
    The value can be **active** or **inactive**.
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "status": "value"
  },
  "path": {
    "credential_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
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
