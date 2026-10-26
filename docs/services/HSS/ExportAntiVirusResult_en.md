# ExportAntiVirusResult

This API is used to export the virus scan result list.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/antivirus/result/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**
    - **common**
    - **test**
    **Default Value**
    None
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --export_size
    optional    integer    query    Exported records
  --file_hash
    optional    string    query    **Definition**
    File hash. The current value is **sha256**.
    **Constraints**
    The value must be a valid SHA-256 hash value.
    **Range**
    The value contains 64 characters.
    **Default Value**
    N/A
  --file_path
    optional    string    query    File path.
  --handle_status
    optional    string    query    **Definition**
    Handling Status
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **unhandled**
      - **handled**
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --malware_name
    optional    string    query    Virus name.
  --manual_isolate
    optional    boolean    query    **Definition**
    Whether the manual isolation button is used.
    **Constraints**
    N/A
    **Range**
    **true** (manual isolation is used) or **false** (manual isolation is not used)
    **Default Value**
    N/A
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
    **Default Value**
    None
  --severities
    optional    string    query    Threat level. The options are as follows:
      - Low
      - Medium
      - High
      - Critical
  --severity_list
    optional    array<string>    query    **Definition**
    Risk level. It has been deprecated.
    **Constraints**
    N/A
    **Range**
    Threat level. The options are as follows:
      - **Low**
      - **Medium**
      - **High**
      - **Critical**
    **Default Value**
    N/A
  --task_name
    optional    string    query    **Definition**
    Task
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --export_headers.[N].[N]
    optional    array<string>    body    Table header
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportAntiVirusResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportAntiVirusResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "export_headers": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "enterprise_project_id": "value",
    "export_size": 1,
    "file_hash": "value",
    "file_path": "value",
    "handle_status": "value",
    "host_name": "value",
    "limit": 1,
    "malware_name": "value",
    "manual_isolate": true,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severities": "value",
    "severity_list": [
      "value1"
    ],
    "task_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ExportAntiVirusResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "9e8***4-d26b-426d-a2be-765930242984"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
