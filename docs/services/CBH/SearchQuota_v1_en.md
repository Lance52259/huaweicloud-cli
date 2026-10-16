# SearchQuota

This API is used to query CBH quota.

- Service: CBH (CBH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cbs/instance/quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CBH SearchQuota/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quota
    integer    Number of CBH instances you can create.
  eip_quota
    integer    Number of EIPs. The default value is 1.
  status_v6
    string    Ipv6 status. By default, null is returned.
  status
    string    Ipv6 status. By default, null is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eip_quota": 1,
  "quota": 0,
  "status": null,
  "status_v6": null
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
