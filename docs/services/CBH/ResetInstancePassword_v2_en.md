# ResetInstancePassword

This API is used to reset the password of user admin, which is used for logging in to the CBH instance over a web client.

- Service: CBH (CBH)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cbs/instance/password`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --new_password
    required    string    body    The new password of user **admin** can contain 8 to 32 characters, including letters, digits, and special characters.
  --server_id
    required    string    body    CBH instance ID, in UUID format.
```

## Examples

```bash
hcloud CBH ResetInstancePassword/v2 --cli-profile=profileName --project_id=value --new_password=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
