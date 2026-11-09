# ListTenantTrustedIpAddresses

This API is used to obtain the IP address whitelist of a tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenant/trusted-ip-addresses`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    **Definition**
    IP address whitelist ID.
  [N].user_id
    integer    **Definition**
    User ID.
  [N].domain_id
    string    **Definition**
    Tenant ID.
  [N].ip_range
    string    **Definition**
    IP address range.
  [N].ip_type
    integer    **Definition**
    Format type.
    - 0: indicates a specified IP address.
    - 1: indicates the IP address range.
    - 2: indicates CIDR.
  [N].ip_start
    string    **Definition**
    Start IP address.
  [N].ip_end
    string    **Definition**
    End IP address.
  [N].view_flag
    integer    **Definition**
    Whether to allow access to the repository.
    - 0: indicates that the access is forbidden.
    - 1: indicates that the access is allowed.
  [N].download_flag
    integer    **Definition**
    Whether to allow code download.
    - 0: indicates that the download is forbidden.
    - 1: indicates that the download is allowed.
  [N].upload_flag
    integer    **Definition**
    Whether to allow code commit.
    - 0: indicates that the commit is forbidden.
    - 1: indicates that the commit is allowed.
  [N].remark
    string    **Definition**
    Remarks.
    **Range**
    Mandatory. Max. 200 characters.
  [N].created_at
    string    **Definition**
    Creation time.
    **Definition**
    MMM dd, yyyy hh:mm:ss a
  [N].updated_at
    string    **Definition**
    Update time.
    **Definition**
    MMM dd, yyyy hh:mm:ss a
  [N].order_flag
    integer    **Definition**
    Sorting.
    - 0: indicates the default rule.
    - 1: indicates the custom rule.
```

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
