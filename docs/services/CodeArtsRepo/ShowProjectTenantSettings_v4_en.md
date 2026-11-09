# ShowProjectTenantSettings

This API is used to obtain tenant settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenant/setting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    optional    string    query    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Constraints**
    When the project_id parameter is transferred, the settings for the tenant who is the project owner are queried.
    **Range**
    A string that can contain 32 characters.
```

## Examples

```bash
hcloud CodeArtsRepo ShowProjectTenantSettings/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  default_encryption_enabled
    boolean    **Definition**
    Whether the default encryption function of the repository is enabled.
  encryption_type
    string    **Definition**
    Encryption type set by the tenant.
    **Range**
    **KMS**, **normal**, or **null**. If the value is **KMS**, KMS encryption is enabled.
  permit_public
    string    **Definition**
    Whether public access is allowed.
    **Range**
    **allow**: Allow. **deny**: Reject.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "default_encryption_enabled": true,
  "encryption_type": "KMS",
  "permit_public": "allow"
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
  "error_code": "DEV-23-50804",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
