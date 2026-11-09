# ChangeVulScanPolicy

This API is used to modify a vulnerability scan policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/vulnerability/scan-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --scan_period
    required    string    body    **Definition**
    Scan period.
    **Constraints**
    N/A
    **Range**
    - **one_day**: every day
    - **three_day**: every three days
    - **one_week**: every week
    - **one_month**: every month
    **Default Value**
    N/A
  --scan_range_type
    required    string    body    **Definition**
    Scope of servers to be scanned.
    **Constraints**
    N/A
    **Range**
    - **all_host**: all servers
    - **specific_host**: specified servers
    **Default Value**
    N/A
  --status
    required    string    body    **Definition**
    Scan policy status.
    **Constraints**
    N/A
    **Range**
    - **open**: enabled
    - **close**: disabled
    
    **Default Value**
    N/A
  --host_ids.[N]
    optional    array<string>    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --scan_vul_types.[N]
    optional    array<string>    body    **Definition**
    Types of the vulnerabilities you want to scan.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
    
    **Default Value**
    N/A
  --time.day_part.[N]
    optional    array<integer>    body    **Definition**
    Dates or days in a week when scans are performed.
    **Constraints**
    N/A
    **Range**
    For dates, the minimum value is 0 and the maximum value is 31.
    For days in a week, the minimum value is 0 and the maximum value is 6.
    **Default Value**
    N/A
  --time.hour_part
    optional    integer    body    **Definition**
    Hour part of the scan time.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 11
    **Default Value**
    N/A
  --time.minute_part
    optional    integer    body    **Definition**
    Minute part of the scan time.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 59
    **Default Value**
    N/A
  --time.next_scan_time
    optional    integer    body    **Definition**
    Next scan time.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2^63-1
    **Default Value**
    N/A
  --time.timezone_offset
    optional    integer    body    **Definition**
    Difference from the standard time zone. For example, the value is -480 for GMT+8.
    **Constraints**
    N/A
    **Range**
    Minimum value: -840; maximum value: 720
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ChangeVulScanPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangeVulScanPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "host_ids": [
      {}
    ],
    "scan_period": "one_day",
    "scan_range_type": "specific_host",
    "scan_vul_types": [
      {}
    ],
    "status": "open",
    "time": {
      "day_part": [
        {}
      ],
      "hour_part": 0,
      "minute_part": 0,
      "next_scan_time": 0,
      "timezone_offset": 0
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ChangeVulScanPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
