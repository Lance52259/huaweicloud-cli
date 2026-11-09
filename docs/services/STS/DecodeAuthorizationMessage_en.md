# DecodeAuthorizationMessage

This API is used to decode the authentication failure cause.

- Service: STS (STS)
- API Version: v1
- Request: `POST /v5/decode-authorization-message`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    **Definition**:
    **security_token** field of a temporary security credential.
    
    **Constraints**:
    When an API is called using a temporary security credential, the HTTP header **X-Security-Token** must be provided.
    
    **Range**:
    N/A
    
    **Default Value**:
    N/A
  --encoded_message
    required    string    body    **Definition**:
    Encrypted authentication failure cause.
    
    **Constraints**:
    The length ranges from 1 to 10,240.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud STS DecodeAuthorizationMessage --cli-profile=profileName --encoded_message=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  decoded_message
    string    **Definition**:
    Plaintext of the authentication failure cause.
    
    **Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "decoded_message": "{\"context\":{\"user_profile\":...\"failure\":\"implicit deny by identity-based policy\"}"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
