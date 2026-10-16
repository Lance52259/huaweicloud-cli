# ListTenantTrustedIpAddresses

This API is used to obtain the IP address whitelist of a tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenant/trusted-ip-addresses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

```bash
hcloud CodeArtsRepo ListTenantTrustedIpAddresses/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "Aug 21, 2023 10:27:09 PM",
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "download_flag": 1,
    "id": 1998,
    "ip_end": "1.1.1.1",
    "ip_range": "1.1.1.1",
    "ip_start": "1.1.1.1",
    "ip_type": 3,
    "order_flag": 0,
    "remark": "",
    "updated_at": "Jul 1, 2024 4:19:31 PM",
    "upload_flag": 1,
    "user_id": 9155,
    "view_flag": 1
  },
  {
    "created_at": "Aug 21, 2023 10:27:09 PM",
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "download_flag": 1,
    "id": 1999,
    "ip_end": "1.1.1.1",
    "ip_range": "1.1.1.1",
    "ip_start": "1.1.1.1",
    "ip_type": 3,
    "order_flag": 0,
    "remark": "",
    "updated_at": "Jul 1, 2024 4:19:31 PM",
    "upload_flag": 1,
    "user_id": 9155,
    "view_flag": 1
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
