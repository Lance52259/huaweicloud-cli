# CreateAntiVirusPolicy

This API is used to create a custom scan policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/antivirus/policy`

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
  --action
    required    string    body    **Definition**
    Action
    **Range**
    - **auto**: automatic handling
    - **manual**: manual handling
  --file_types.[N]
    required    array<integer>    body    File type. The options are as follows:
      - 0: all
      - 1: executable
      - 2: compression
      - 3: script
      - 4: document
      - 5: image
      - 6: audio and video
  --host_ids.[N]
    required    array<string>    body    Policy management server list
  --policy_name
    required    string    body    Policy name
  --start_type
    required    string    body    **Definition**
    Startup mode.
    **Range**
    Its value can be:
    - **now**: Start now.
      - **later**: Start later.
      - **period**: Start periodically.
  --whether_paid_task
    required    boolean    body    Whether the scan task is paid.
  --ignore_dir
    optional    string    body    Excluded directories. Use semicolons (;) to separate multiple directories.
  --scan_dir
    optional    string    body    Scan directories. Use semicolons (;) to separate multiple directories.
  --scan_hour
    optional    integer    body    Scan hours (The parameter is available only when the startup type is period.)
  --scan_minute
    optional    integer    body    Scan minutes (This parameter is valid only when the startup type is period.)
  --scan_period
    optional    string    body    Start type. Its value can be:
      - day: every day
      - week: weekly
      - month: every month
  --scan_period_date
    optional    integer    body    Scan period date. (1-28) When the scan period is week, 1-7 indicates Sunday to Saturday. When the scan period is month, 1-28 indicates the first day to 28th day of each month.
  --scan_time
    optional    integer    body    Scan timestamp, in milliseconds. (This parameter is valid only when the startup type is later.)
  --scan_type
    optional    string    body    **Definition**
    Job type
    **Range**
    Its value can be:
      - **quick**: quick scan
      - **full**: full disk scan
      - **custom**: custom scan
  --task_id
    optional    string    body    **Definition**
    Task ID.
    **Range**
    The value can contain 1 to 64 characters.
  --timezone_offset
    optional    integer    body    Time zone offset (unit: minute). This parameter is valid only when the start type is period.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateAntiVirusPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateAntiVirusPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "auto",
    "file_types": [
      {}
    ],
    "host_ids": [
      {}
    ],
    "ignore_dir": "/root",
    "policy_name": "string",
    "scan_dir": "/root",
    "scan_hour": 16,
    "scan_minute": 56,
    "scan_period": "day",
    "scan_period_date": 1,
    "scan_time": 1615564800000,
    "scan_type": "quick",
    "start_type": "now",
    "task_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
    "timezone_offset": -480,
    "whether_paid_task": true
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
hcloud HSS CreateAntiVirusPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    Job ID.
    **Range**
    The value can contain 1 to 64 characters.
  policy_id
    string    **Definition**
    Policy ID
    **Range**
    The value can contain 1 to 64 characters.
  result
    boolean    **Definition**
    Indicates whether all operations are successful.
    **Range**
    - **true**: yes
    - **false**: no
  fail_reasons.[N].reason
    string    **Definition**
    Cause
    **Range**
    Length: 1 to 100 characters
  fail_reasons.[N].host_id
    string    **Definition**
    Host ID
    **Range**
    The value can contain 1 to 64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fail_reasons": [
    {
      "host_id": "xxx",
      "reason": "xxx"
    }
  ],
  "policy_id": "xxx",
  "result": true,
  "task_id": "xxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
