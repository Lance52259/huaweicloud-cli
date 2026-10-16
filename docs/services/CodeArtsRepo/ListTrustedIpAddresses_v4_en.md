# ListTrustedIpAddresses

This API is used to obtain the repository IP address whitelist.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{id}}/trusted-ip-addresses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    integer    path    **Definition**
    Repository ID, which is the numeric ID next to repository ID on the repository homepage.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

```bash
hcloud CodeArtsRepo ListTrustedIpAddresses/v4 --cli-profile=profileName --id=1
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
    "created_at": "Jul 22, 2024 2:42:46 PM",
    "download_flag": 1,
    "id": 19324,
    "ip_end": "255.255.255.255",
    "ip_range": "255.255.255.255",
    "ip_start": "255.255.255.255",
    "ip_type": 3,
    "order_flag": 0,
    "repository_id": 2111897848,
    "updated_at": "Jul 22, 2024 2:42:46 PM",
    "upload_flag": 1,
    "view_flag": 1
  },
  {
    "created_at": "Jul 22, 2024 2:42:46 PM",
    "download_flag": 1,
    "id": 19325,
    "ip_end": "1:1:1:1:1:1:1:1",
    "ip_range": "1:1:1:1:1:1:1:1",
    "ip_start": "1:1:1:1:1:1:1:1",
    "ip_type": 0,
    "order_flag": 0,
    "repository_id": 2111897848,
    "updated_at": "Jul 22, 2024 2:42:46 PM",
    "upload_flag": 1,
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
