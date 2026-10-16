# ShowVulScanPolicy

This API is used to query a vulnerability scan policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/scan-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud HSS ShowVulScanPolicy --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scan_period
    string    **Definition**
    Scan period.
    **Range**
    - **one_day**: every day
    - **three_day**: every three days
    - **one_week**: every week
    - **one_month**: every month
  scan_vul_types.[N]
    array<string>    **Definition**
    Types of the vulnerabilities you want to scan.
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
  scan_range_type
    string    **Definition**
    Scope of servers to be scanned.
    **Range**
    - **all_host**: all servers
    - **specific_host**: specified servers
  host_ids.[N]
    array<string>    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 128 characters.
  total_host_num
    integer    **Definition**
    Total number of servers that can be scanned for vulnerabilities.
    **Range**
    The value range is 0 to 20,000.
  status
    string    **Definition**
    Scan policy status.
    **Range**
    - **open**: enabled
    - **close**: disabled
  time.day_part.[N]
    array<integer>    **Definition**
    Dates or days in a week when scans are performed.
    **Range**
    For dates, the minimum value is 0 and the maximum value is 31.
    For days in a week, the minimum value is 0 and the maximum value is 6.
  time.hour_part
    integer    **Definition**
    Hour part of the scan time.
    **Range**
    Minimum value: 0; maximum value: 11
  time.minute_part
    integer    **Definition**
    Minute part of the scan time.
    **Range**
    Minimum value: 0; maximum value: 59
  time.next_scan_time
    integer    **Definition**
    Next scan time.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  time.timezone_offset
    integer    **Definition**
    Difference from the standard time zone. For example, the value is -480 for GMT+8.
    **Range**
    Minimum value: -840; maximum value: 720
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_ids": [
    "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  ],
  "scan_period": "one_day",
  "scan_range_type": "specific_host",
  "scan_vul_types": [
    "linux_vul"
  ],
  "status": "open",
  "time": {
    "day_part": [
      1,
      2
    ],
    "hour_part": 0,
    "minute_part": 1,
    "next_scan_time": 1778874953990,
    "timezone_offset": 8
  },
  "total_host_num": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
