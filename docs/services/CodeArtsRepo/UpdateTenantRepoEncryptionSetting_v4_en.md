# UpdateTenantRepoEncryptionSetting

This API is used to modify the repository encryption configurations of the current tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/tenants/{{tenant_id}}/repo-encryption/setting`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --tenant_id
    required    string    path    **Definition**
    Tenant ID.
  --cmk_key_id
    optional    string    body    **Definition**
    ID of the encryption master key.
    **Range**
    The value must contain 1 to 1,000 characters.
  --cmk_key_name
    optional    string    body    **Definition**
    Name of the encryption master key.
    **Range**
    The value must contain 1 to 1,000 characters.
  --default_encryption_enabled
    optional    boolean    body    **Definition**
    Whether to enable the default encryption settings under the tenant.
  --encryption_type
    optional    string    body    **Definition**:
    Encryption type.
    **Range**: 
    **KMS** indicates that KMS encryption is enabled. **normal** or **null** indicates that KMS encryption is disabled.
  --tenant_id
    optional    string    body    **Definition**
    Tenant ID.
    **Range**
    The value must contain 1 to 1,000 characters.
```

## Examples

1. Run `hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cmk_key_id": "value",
    "cmk_key_name": "value",
    "default_encryption_enabled": true,
    "encryption_type": "value",
    "tenant_id": "value"
  },
  "path": {
    "tenant_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cmk_key_id": "7308c1b8-557f-453a-aef7-28643f49cf1e",
  "cmk_key_name": "test111",
  "default_encryption_enabled": false,
  "encryption_type": "KMS",
  "id": 8,
  "key_state": 2,
  "region": "cn-north-7",
  "region_type": "primary",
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
