# ShowTenantDevelopMode

This API is used to check the development mode of the current tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenant/develop-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CodeArtsRepo ShowTenantDevelopMode/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  cr_enable
    boolean    **Definition**
    Whether to enable the change request mode.
  repo_encryption_enabled
    boolean    **Definition**
    Whether to enable the encryption settings under the tenant.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "cr_enable": true,
  "repo_encryption_enabled": true
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
