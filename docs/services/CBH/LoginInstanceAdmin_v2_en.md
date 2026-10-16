# LoginInstanceAdmin

This API is used to log in to a CBH instance console as user admin.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/instances/{{server_id}}/admin-url`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    CBH instance ID, in UUID format.
    
    For details about how to obtain the value, see " Viewing CBH Instance Details" in *Cloud Bastion Host User Guide*.
```

## Examples

```bash
hcloud CBH LoginInstanceAdmin/v2 --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  admin_url
    string    URL for logging in to a CBH instance as user admin.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "admin_url": "https://x.x.x.x:443?cbhinfo=xxxx"
}
```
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
