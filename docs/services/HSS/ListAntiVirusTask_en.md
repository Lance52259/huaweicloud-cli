# ListAntiVirusTask

This API is used to view the virus scan task list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/task`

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
  --whether_paid_task
    required    boolean    query    **Definition**
    Whether the scan task is paid.
    **Constraints**
    Mandatory. Only Boolean values can be specified.
    **Range**
    **true** (paid task), **false** (free task)
    **Default Value**
    N/A
  --begin_time
    optional    string    query    **Definition**
    Start time of a customized filtering task. (The task start time is later than or equal to the end time.)
    **Constraints**
    This parameter is mutually exclusive with **last_days**. The parameters must be passed together with **end_time**, and the format must be valid.
    **Range**
    UTC time zone. The format is YYYY-MM-DD HH:MM:SS.
    **Default Value**
    N/A
  --end_time
    optional    string    query    **Definition**
    End time of a customized filtering task. (The task start time is less than or equal to the end time.)
    **Constraints**
    This parameter is mutually exclusive with **last_days**. The parameters must be transferred together with **begin_time** and not earlier than **begin_time**.
    **Range**
    UTC time zone. The format is YYYY-MM-DD HH:MM:SS.
    **Default Value**
    N/A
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
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --host_task_status
    optional    array<string>    query    Server scan status.
    **Definition**
    Server scan status
    **Constraints**
    N/A
    **Range**
    The options are as follows:
      - scanning
      - success
      - fail
      - cancel: Cancel the scan.
    **Default Value**
    N/A
  --last_days
    optional    integer    query    **Definition**
    Query time range (days).
    **Constraints**
    This parameter is mutually exclusive with **begin_time** and **end_time**. They cannot be specified at the same time. If they are all specified, the setting of **last_days** will be applied.
    **Range**
    Minimum value: 1; maximum value: 90 (tasks in the last 90 days can be queried.)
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
  --task_name
    optional    string    query    **Definition**
    Task name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --task_status
    optional    string    query    **Definition**
    Task status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
      - **scanning**
      - **cancel**
      - **fail**
      - **finish**
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAntiVirusTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAntiVirusTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "host_task_status": [
      "value1"
    ],
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "task_name": "value",
    "task_status": "value",
    "whether_paid_task": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAntiVirusTask --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].task_id
    string    **Definition**
    Task ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].task_name
    string    **Definition**
    Task
    **Range**
    Each tag value can contain a maximum of 255 Unicode characters.
  data_list.[N].scan_type
    string    **Definition**
    Job type
    **Range**
    Its value can be:
      - **quick**: quick scan
      - **full**: full disk scan
      - **custom**: custom scan
  data_list.[N].start_type
    string    **Definition**
    Startup mode.
    **Range**
    Its value can be:
    - **now**: Start now.
      - **later**: Start later.
      - **period**: Start periodically.
  data_list.[N].action
    string    **Definition**
    Action
    **Range**
    - **auto**: automatic handling
    - **manual**: manual handling
  data_list.[N].start_time
    integer    **Definition**
    Attack
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].task_status
    string    **Definition**
    Task status.
    **Range**
    The options are as follows:
      - **scanning**
      - **finish**
  data_list.[N].host_num
    integer    **Definition**
    Associated servers.
    **Range**
    The value is a non-negative integer. The minimum value is 0.
  data_list.[N].success_host_num
    integer    **Definition**
    Number of servers that are successfully scanned.
    **Range**
    The value is a non-negative integer. The minimum value is 0.
  data_list.[N].fail_host_num
    integer    **Definition**
    Number of servers that fail to be scanned.
    **Range**
    The value is a non-negative integer. The minimum value is 0.
  data_list.[N].cancel_host_num
    integer    **Definition**
    Number of servers where tasks are canceled.
    **Range**
    The value is a non-negative integer. The minimum value is 0.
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
  data_list.[N].host_info_list.[N].start_time
    integer    **Definition**
    Attack
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].host_info_list.[N].run_duration
    integer    **Definition**
    Running Duration
    **Range**
    The value is a non-negative integer. The minimum value is 0. Unit: s
  data_list.[N].host_info_list.[N].scan_progress
    string    **Definition**
    Scan progress
    **Range**
    The value is a string in percentage (for example, 50%) or a numeric string in the range 0 to 100.
  data_list.[N].host_info_list.[N].virus_num
    integer    **Definition**
    Detected viruses
    **Range**
    The value is a non-negative integer. The minimum value is 0.
  data_list.[N].host_info_list.[N].scan_file_num
    integer    **Definition**
    Scanned files
    **Range**
    The value is a non-negative integer. The minimum value is 0.
  data_list.[N].host_info_list.[N].host_task_status
    string    **Definition**
    Server scan status
    **Range**
    - **scanning**: scanning
    - **success**: The scan succeeded.
    - **fail**: The scan failed.
    - **cancel**: The scan is canceled.
  data_list.[N].host_info_list.[N].fail_reason
    string    **Definition**
    Failure cause.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].host_info_list.[N].deleted
    boolean    **Definition**
    Delete {0}
    **Range**
    Its value can be:
      - **true**: deleted
      - **false**: not deleted
  data_list.[N].host_info_list.[N].whether_using_quota
    integer    **Definition**
    Whether the pay-per-use virus scan quota is used.
    **Range**
    **0** (not used), **1** (used)
  data_list.[N].host_info_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].host_info_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].host_info_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  data_list.[N].host_info_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    - **installed**
    - **not_installed**
     - **online**
    - **offline**
    - **install_failed**
    - **installing**
    - **not_online**: All status except online. This value is used only as a query condition.
  data_list.[N].host_info_list.[N].protect_status
    string    **Definition**
    Protection status
    **Range**
     - **closed**
     - **opened**
  data_list.[N].host_info_list.[N].os_name
    string    **Definition**
    OS name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_info_list.[N].os_version
    string    **Definition**
    System version
    **Range**
    The value contains 0 to 64 characters.
  data_list.[N].rescan
    boolean    Whether to rescan
  data_list.[N].whether_paid_task
    boolean    Whether the scan task is paid.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "action": "manual",
      "cancel_host_num": 0,
      "fail_host_num": 0,
      "host_info_list": [
        {
          "agent_id": "5dd59023ad***02f9f43743dff3b8172**271ad36e5aedecf327119",
          "agent_status": "online",
          "asset_value": "common",
          "deleted": false,
          "host_id": "eedf8817-f486-4c4f-a395-b8373ecc7ef4",
          "host_name": "agentcompile-2",
          "host_status": "ACTIVE",
          "host_task_status": "scanning",
          "os_name": "EulerOS",
          "os_type": "Linux",
          "os_version": "2.5",
          "private_ip": "172.16.0.**",
          "protect_status": "opened",
          "public_ip": "100.85.219.**",
          "run_duration": 0,
          "scan_file_num": 0,
          "scan_progress": "0%",
          "start_time": 1737532317458,
          "virus_num": 4,
          "whether_using_quota": 0
        }
      ],
      "host_num": 1,
      "rescan": false,
      "scan_type": "quick",
      "start_time": 1737532317458,
      "start_type": "now",
      "success_host_num": 0,
      "task_id": "291***af8-7ba2-4a39-9522-d1***2033db",
      "task_name": "Quick Scan-20250122155127",
      "task_status": "scanning",
      "whether_paid_task": false
    }
  ],
  "total_num": 126
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
