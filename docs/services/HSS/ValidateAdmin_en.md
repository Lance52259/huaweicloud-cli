# ValidateAdmin

This API is used to check whether the current account is an administrator account (organization administrator or delegated administrator).

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/setting/account/admin`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ValidateAdmin --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_admin_account
    boolean    Administrator account
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_admin_account": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
