# ListTasks

This API is used to obtain the job list.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/common/tasks/batch-query`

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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --task_type
    required    string    body    Task type. The options are as follows:
      - cluster_scan
      - iac_scan
  --cluster_scan_info.scan_type_list.[N]
    optional    array<string>    body    Scan item type. The options are as follows:
    - **cluster_vul**: cluster vulnerability
      - **risk_assessment**: risk assessment
      - **benchmark**: security and compliance
  --end_create_time
    optional    integer    body    End time of the query by task creation time range.
  --iac_scan_info.file_type
    optional    string    body    File type. The options are as follows:
    - **dockerfile**: Dockerfile file
    - **k8s_yaml**: Kubernetes YAML file
  --sort_dir
    optional    string    body    Sorting method. The options are as follows:
      - **desc**: descending order
      - **asc**: ascending order
  --sort_key
    optional    string    body    Sorting fields. The options are as follows:
      - **start_time**
  --start_create_time
    optional    integer    body    Start time of the query by task creation time range.
  --task_id
    optional    string    body    ID of the created task.
  --task_name
    optional    string    body    Fuzzy match task name
  --task_status
    optional    string    body    Task status. The options are as follows:
      - ready: The task is waiting to be executed.
      - running: The task is running.
      - finished: The task is complete.
  --trigger_type
    optional    string    body    Task triggering type. The options are as follows:
      - manual: indicates that the task is manually created.
      - schedule: scheduled task
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_scan_info": {
      "scan_type_list": [
        {}
      ]
    },
    "end_create_time": 1745311451000,
    "iac_scan_info": {
      "file_type": "dockerfile"
    },
    "sort_dir": "desc",
    "sort_key": "start_time",
    "start_create_time": 1745311451000,
    "task_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
    "task_name": "taskName",
    "task_status": "running",
    "task_type": "cluster_scan",
    "trigger_type": "manual"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of tasks in the task list
  data_list.[N].task_id
    string    ID of the created task.
  data_list.[N].task_type
    string    Task type. The options are as follows:
      - cluster_scan
      - iac_scan
  data_list.[N].task_name
    string    Task name
  data_list.[N].trigger_type
    string    Task triggering type. The options are as follows:
      - manual: indicates that the task is manually created.
      - schedule: scheduled task
  data_list.[N].task_status
    string    Task status. The options are as follows:
      - ready: The task is waiting to be executed.
      - running: The task is running.
      - finished: The task is complete.
  data_list.[N].start_time
    integer    Specifies the time when a task starts.
  data_list.[N].end_time
    integer    Time when a job ended.
  data_list.[N].estimated_time
    integer    Estimated remaining time required for ending the current task, in minutes.
  data_list.[N].cluster_scan_info.scan_type_list.[N]
    array<string>    Scan item type. The options are as follows:
      - cluster_vul: cluster vulnerability
      - risk_assessment: risk assessment
      - Benchmark: security compliance
  data_list.[N].cluster_scan_info.scanning_cluster_num
    integer    Number of clusters that are being scanned in the current task.
  data_list.[N].cluster_scan_info.success_cluster_num
    integer    Number of clusters that are successfully scanned in the current task.
  data_list.[N].cluster_scan_info.failed_cluster_num
    integer    Number of clusters that fail to be scanned in the current task.
  data_list.[N].iac_scan_info.file_type
    string    File type. The options are as follows:
    - **dockerfile**: Dockerfile file
    - **k8s_yaml**: Kubernetes YAML file
  data_list.[N].iac_scan_info.scan_file_num
    integer    Total number of files scanned by the current task.
  data_list.[N].iac_scan_info.success_file_num
    integer    Number of files that are successfully scanned in the current task.
  data_list.[N].iac_scan_info.failed_file_num
    integer    Number of files that fail to be scanned in the current task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_scan_info": {
        "failed_cluster_num": 1,
        "scan_type_list": [
          "cluster_vul"
        ],
        "scanning_cluster_num": 2,
        "success_cluster_num": 1
      },
      "end_time": 1745311451000,
      "estimated_time": 5,
      "start_time": 1745311451000,
      "task_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
      "task_status": "running",
      "task_type": "cluster_scan",
      "trigger_type": "manual"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
