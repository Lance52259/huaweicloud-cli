# UpdateTenantRepoEncryptionSetting

This API is used to modify the repository encryption configurations of the current tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/tenants/{{tenant_id}}/repo-encryption/setting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
