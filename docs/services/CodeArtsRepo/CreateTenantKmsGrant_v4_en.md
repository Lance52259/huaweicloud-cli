# CreateTenantKmsGrant

This API is used to create KMS authorization delegated by the current tenant to CodeArts Repo.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/tenants/{{tenant_id}}/repo-encryption/kms-grant`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    **Definition**
    Tenant ID.
```

## Examples

```bash
hcloud CodeArtsRepo CreateTenantKmsGrant/v4 --cli-profile=profileName --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tenant_id
    string    **Definition**
    Tenant ID.
    **Range**
    The value must contain 1 to 1,000 characters.
  assumed
    boolean    **Definition**
    Whether granted delegation and authorization.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assumed": true,
  "tenant_id": "159b65b41ead484d8ddff250a4731781"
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
