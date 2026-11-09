# ListTenantCmks

This API is used to obtain the list of client master keys (CMKs) hosted by KMS for the current tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenants/{{tenant_id}}/repo-encryption/cmks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    **Definition**
    Tenant ID.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

```bash
hcloud CodeArtsRepo ListTenantCmks/v4 --cli-profile=profileName --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  [N].cmk_key_name
    string    **Definition**
    Name of the encryption master key.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].cmk_key_id
    string    **Definition**
    ID of the encryption master key.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].key_state
    string    **Definition**
    Status of the encryption master key.
    **Range**
    **1**: To-be-activated. **2**: Enabled. **3**: Disabled. **4**: Pending deletion. **5**: Pending import.
```

## Output Examples

### Successful response example (HTTP 202)

```json
[
  {
    "cmk_key_id": "7308c1b8-557f-453a-aef7-28643f49cf1e",
    "cmk_key_name": "test111",
    "key_state": "2"
  }
]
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
