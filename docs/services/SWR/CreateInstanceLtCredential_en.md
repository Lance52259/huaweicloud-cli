# CreateInstanceLtCredential

Create Long-Term Access Credentials

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/long-term-credential`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --name
    required    string    body    Long-term access credential name, starting with lowercase letters or digits, followed by lowercase letters, digits, dots, underscores, or hyphens (dots, underscores, and hyphens cannot be consecutive), ending with lowercase letters or digits, 1-64 characters long.
```

## Examples

```bash
hcloud SWR CreateInstanceLtCredential --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  auth_token
    string    Access credential password
  created_at
    string    Creation time
  expire_date
    string    Expiration time
  token_id
    string    Access credential ID
  user_id
    string    Access credential username
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "auth_token": "abc123xyz789",
  "created_at": "2023-10-20T15:30:00Z",
  "expire_date": "2023-10-21T15:30:00Z",
  "token_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "test_user_123"
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
