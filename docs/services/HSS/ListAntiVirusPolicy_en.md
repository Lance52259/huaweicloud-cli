# ListAntiVirusPolicy

This API is used to query the custom scan policy list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/policy`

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
    Mandatory.
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    0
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
  --policy_name
    optional    string    query    Policy name
  --scan_type
    optional    string    query    **Definition**
    Task type.
    **Constraints**
    N/A
    **Range**
      - **quick**: quick scan
      - **full**: full disk scan
    - **custom**: custom scan
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAntiVirusPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAntiVirusPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_name": "value",
    "scan_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAntiVirusPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].policy_id
    string    Policy ID
  data_list.[N].policy_name
    string    Policy name
  data_list.[N].start_type
    string    **Definition**
    Startup mode.
    **Range**
    Its value can be:
    - **now**: Start now.
      - **later**: Start later.
      - **period**: Start periodically.
  data_list.[N].scan_period
    string    Start type. Its value can be:
      - day: every day
      - week: weekly
      - month: every month
  data_list.[N].scan_period_date
    integer    Scan period date. (1-28) When the scan period is week, 1-7 indicates Sunday to Saturday. When the scan period is month, 1-28 indicates the first day to 28th day of each month.
  data_list.[N].scan_time
    integer    Scan timestamp, in milliseconds. (This parameter is valid only when the startup type is later.)
  data_list.[N].scan_hour
    integer    Scan hours (The parameter is available only when the startup type is period.)
  data_list.[N].scan_minute
    integer    Scan minutes (This parameter is valid only when the startup type is period.)
  data_list.[N].next_start_time
    integer    Next startup time, in milliseconds
  data_list.[N].scan_dir
    string    Scan directories. Use semicolons (;) to separate multiple directories.
  data_list.[N].ignore_dir
    string    Excluded directories. Use semicolons (;) to separate multiple directories.
  data_list.[N].action
    string    **Definition**
    Action
    **Range**
    - **auto**: automatic handling
    - **manual**: manual handling
  data_list.[N].invalidate
    boolean    Invalid. The options are as follows:
    - **true**: yes
    - **false**: no
  data_list.[N].host_num
    integer    **Definition**
    Number of affected servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].host_info_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_info_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_info_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_info_list.[N].public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].host_info_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].whether_paid_task
    boolean    Whether the scan task is paid.
  data_list.[N].file_type_list.[N]
    array<integer>    File type. The options are as follows:
      - 0: all
      - 1: executable
      - 2: compression
      - 3: script
      - 4: document
      - 5: image
      - 6: audio and video
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "action": "manual",
      "file_type_list": [
        1,
        2,
        3,
        4,
        6
      ],
      "host_info_list": [],
      "host_num": 0,
      "ignore_dir": "/test",
      "invalidate": true,
      "next_start_time": 1737538800000,
      "policy_id": "16***0dc-94cb-4ca3-9087-06***cd168c1",
      "policy_name": "Custom Scan - 20240418173443",
      "scan_dir": "",
      "scan_hour": 17,
      "scan_minute": 40,
      "scan_period": "day",
      "scan_period_date": 1,
      "start_type": "period",
      "whether_paid_task": false
    }
  ],
  "total_num": 85
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
