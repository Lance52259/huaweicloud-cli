# DeleteTrustedIpAddress

This API is used to delete the repository IP address whitelist.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `DELETE /v4/projects/{{id}}/trusted-ip-addresses/{{ip_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    integer    path    **Definition**
    Repository ID, which is the numeric ID next to repository ID on the repository homepage.
  --ip_id
    required    integer    path    **Definition**
    IP address whitelist ID.
```

## Examples

```bash
hcloud CodeArtsRepo DeleteTrustedIpAddress/v4 --cli-profile=profileName --id=1 --ip_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "success"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
