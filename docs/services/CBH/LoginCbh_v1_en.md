# LoginCbh

Obtain the login-free link for the current IAM user to log in to the bastion host.

- Service: CBH (CBH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cbs/instance/login`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    body    CBH instance ID, in the UUID format.
```

## Examples

```bash
hcloud CBH LoginCbh/v1 --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  login_url
    string    AM login link
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "login_url": "https://x.x.x.x:443?cbhinfo=xxxx"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "The request parameter is invalid.",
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
  "description": "CBH instances not found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
