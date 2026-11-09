# UpdateTrustedIpAddress

This API is used to modify the repository IP address whitelist.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/projects/{{id}}/trusted-ip-addresses/{{ip_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    integer    path    **Definition**
    Repository ID, which is the numeric ID next to repository ID on the repository homepage.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "download_flag": 0,
    "ip_end": "string",
    "ip_start": "string",
    "ip_type": 0,
    "remark": "string",
    "upload_flag": 0,
    "view_flag": 0
  },
  "path": {
    "id": 1,
    "ip_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Whitelist ID.
  repository_id
    integer    **Definition**
    Repository ID.
  ip_range
    string    **Definition**
    IP address range.
  ip_type
    integer    **Definition**
    Format type.
    - 0: indicates a specified IP address.
    - 1: indicates the IP address range.
    - 2: indicates CIDR.
  ip_start
    string    **Definition**
    Start IP address.
  ip_end
    string    **Definition**
    End IP address.
  view_flag
    integer    **Definition**
    Whether to allow access to the repository.
    - 0: indicates that the access is forbidden.
    - 1: indicates that the access is allowed.
  download_flag
    integer    **Definition**
    Whether to allow code download.
    - 0: indicates that the download is forbidden.
    - 1: indicates that the download is allowed.
  upload_flag
    integer    **Definition**
    Whether to allow code commit.
    - 0: indicates that the commit is forbidden.
    - 1: indicates that the commit is allowed.
  remark
    string    **Definition**
    Remarks.
    **Range**
    Mandatory. Max. 200 characters.
  created_at
    string    **Definition**
    Creation time.
    **Definition**
    MMM dd, yyyy hh:mm:ss a
  updated_at
    string    **Definition**
    Update time.
    **Definition**
    MMM dd, yyyy hh:mm:ss a
  order_flag
    integer    **Definition**
    Sorting.
    - 0: indicates the default rule.
    - 1: indicates the custom rule.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "download_flag": 1,
  "id": 19326,
  "ip_end": "1:1:1:1:1:1:1:1",
  "ip_range": "1:1:1:1:1:1:1:1",
  "ip_start": "1:1:1:1:1:1:1:1",
  "ip_type": 0,
  "order_flag": 1,
  "remark": "",
  "repository_id": 2111897848,
  "upload_flag": 1,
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
