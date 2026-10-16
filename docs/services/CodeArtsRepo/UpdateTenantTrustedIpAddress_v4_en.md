# UpdateTenantTrustedIpAddress

This API is used to modify a tenant IP address whitelist.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/tenant/trusted-ip-addresses/{{ip_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ip_id
    required    integer    path    **Definition**
    IP address whitelist ID.
  --download_flag
    optional    integer    body    **Definition**
    Whether to allow code download.
    - 0: indicates that the download is forbidden.
    - 1: indicates that the download is allowed.
  --ip_end
    optional    string    body    **Definition**
    End IP address.
  --ip_start
    optional    string    body    **Definition**
    Start IP address.
  --ip_type
    optional    integer    body    **Definition**
    Format type.
    - 0: indicates a specified IP address.
    - 1: indicates the IP address range.
    - 2: indicates CIDR.
  --remark
    optional    string    body    **Definition**
    Remarks.
    **Range**
    Mandatory. Max. 200 characters.
  --upload_flag
    optional    integer    body    **Definition**
    Whether to allow code commit.
    - 0: indicates that the commit is forbidden.
    - 1: indicates that the commit is allowed.
  --view_flag
    optional    integer    body    **Definition**
    Whether to allow access to the repository.
    - 0: indicates that the access is forbidden.
    - 1: indicates that the access is allowed.
```

## Examples

1. Run `hcloud CodeArtsRepo UpdateTenantTrustedIpAddress/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateTenantTrustedIpAddress/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "download_flag": 1,
    "ip_end": "value",
    "ip_start": "value",
    "ip_type": 1,
    "remark": "value",
    "upload_flag": 1,
    "view_flag": 1
  },
  "path": {
    "ip_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateTenantTrustedIpAddress/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "159b65b41ead484d8ddff250a4731781",
  "download_flag": 1,
  "id": 19326,
  "ip_end": "1.1.1.1",
  "ip_range": "1.1.1.1",
  "ip_start": "1.1.1.1",
  "ip_type": 0,
  "order_flag": 1,
  "remark": "",
  "upload_flag": 1,
  "user_id": 7574,
  "view_flag": 1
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
