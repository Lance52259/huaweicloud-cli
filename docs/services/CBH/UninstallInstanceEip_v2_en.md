# UninstallInstanceEip

This API is used to unbind an EIP from a CBH instance.

- Service: CBH (CBH)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cbs/instance/{{server_id}}/eip/unbind`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    CBH instance ID, in UUID format.
    
    For details about how to obtain the value, see " Viewing CBH Instance Details" in *Cloud Bastion Host User Guide*.
  --publicip_id
    required    string    body    EIP ID, in UUID format.
```

## Examples

```bash
hcloud CBH UninstallInstanceEip/v2 --cli-profile=profileName --project_id=value --server_id=value --publicip_id=value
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
