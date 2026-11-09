# ShowTenantRepoEncryptionSetting

This API is used to obtain the repository encryption configurations of the current tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenants/{{tenant_id}}/repo-encryption/setting`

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
hcloud CodeArtsRepo ShowTenantRepoEncryptionSetting/v4 --cli-profile=profileName --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  tenant_id
    string    **Definition**
    Tenant ID.
    **Range**
    The value must contain 1 to 1,000 characters.
  encryption_type
    string    **Definition**:
    Encryption type.
    **Range**: 
    **KMS** indicates that KMS encryption is enabled. **normal** or **null** indicates that KMS encryption is disabled.
  default_encryption_enabled
    boolean    **Definition**
    Whether to enable the default encryption settings under the tenant.
  cmk_key_name
    string    **Definition**
    Name of the encryption master key.
    **Range**
    The value must contain 1 to 1,000 characters.
  cmk_key_id
    string    **Definition**
    ID of the encryption master key.
    **Range**
    The value must contain 1 to 1,000 characters.
  id
    integer    **Definition**
    Record ID.
  key_state
    string    **Definition**
    Status of the encryption master key.
    **Range**
    **1**: To-be-activated. **2**: Enabled. **3**: Disabled. **4**: Pending deletion. **5**: Pending import.
  region
    string    **Definition**
    Current region.
    **Range**
    The value must contain 1 to 1,000 characters.
  region_type
    string    **Definition**
    Region type.
    **Range**
    The value must contain 1 to 1,000 characters.
```

## Output Examples

### Successful response example (HTTP 202)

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
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
