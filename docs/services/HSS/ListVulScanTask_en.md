# ListVulScanTask

This API is used to query the vulnerability scan tasks.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/scan-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --max_start_time
    optional    integer    query    Maximum start time of a scan task.
  --min_start_time
    optional    integer    query    Minimum start time of a scan task.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --scan_type
    optional    string    query    Type of a scan task. The options are as follows:
      -manual
      -schedule
  --task_id
    optional    string    query    Scan task ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulScanTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulScanTask --skeleton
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
    "max_start_time": 1,
    "min_start_time": 1,
    "offset": 1,
    "scan_type": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number
  data_list.[N].id
    string    Task ID
  data_list.[N].scan_type
    string    Type of a scan task. The options are as follows:
      -manual
      -schedule
  data_list.[N].start_time
    integer    Start time of a scan task.
  data_list.[N].end_time
    integer    End time of a scan task.
  data_list.[N].scan_vul_types.[N]
    array<string>    Operation type. The options are as follows:
      -linux_vul: Linux vulnerability
      -windows_vul: Windows vulnerability
      -web_cms: Web-CMS vulnerability
      -app_vul: application vulnerability
      -urgent_vul: emergency vulnerability
  data_list.[N].status
    string    Execution status of a scan task. The options are as follows:
      -running
      -finished
  data_list.[N].scanning_host_num
    integer    Number of servers are being scanned
  data_list.[N].success_host_num
    integer    Number of servers have been successfully scanned
  data_list.[N].failed_host_num
    integer    Number of servers fail to be scanned
  data_list.[N].estimated_time
    integer    Expected completion time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "end_time": 1679042408295,
      "failed_host_num": 1,
      "id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
      "scan_type": "manual",
      "scan_vul_types": [
        "linux_vul"
      ],
      "scanning_host_num": 1,
      "start_time": 1679042408195,
      "status": "running",
      "success_host_num": 1
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
