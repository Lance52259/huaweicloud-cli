# ListFlinkJobs

This API is used to query the list of the current user's jobs. You can set the job ID as the ID and query jobs whose IDs are greater than or less than the ID. You can also query jobs in specific status, for example, in running status or other. By default, all jobs are queried.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/streaming/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_type
    optional    string    query    Parameter explanation: job type Example: Flink_jar_job
    Constraints and limitations: not have
    Value range: Flink_sql_job (Flink SQL job) Flink_opensource_stqlejob (Flink Open Source SQL Job) Flink_sql_ edge job (Flink SQL edge job) Flink_jar_job (Flink custom job)
    Default value: not have
  --limit
    optional    integer    query    Parameter explanation: The number of data returned. Default is 10 Example: 100
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: 10
  --name
    optional    string    query    Parameter explanation: job name Example: myjob
    Constraints and limitations: A string with a length of [0,57]
    Value range: not have
    Default value: not have
  --offset
    optional    integer    query    Parameter explanation: Job offset Example: 10000
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: 0
  --order
    optional    string    query    Parameter explanation: Sort query results Example: ASC
    Constraints and limitations: not have
    Value range: asc desc
    Default value: desc
  --queue_name
    optional    string    query    Parameter explanation: queue name Example: queue1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --root_job_id
    optional    integer    query    Parameter explanation: Edge parent job ID, used to query the child jobs of a specified edge job. Without this parameter, query all non edge jobs and edge parent jobs, excluding edge sub jobs Example: 548483
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --show_detail
    optional    boolean    query    Parameter explanation: Do you want to return the homework details information Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: false
  --status
    optional    string    query    Parameter explanation: job status Example: job_submitting
    Constraints and limitations: not have
    Value range: job_init job_submitting job_submit_fail job_running job_running_exception job_downloading job_idle job_canceling job_cancel_success job_cancel_fail job_savepointing job_arrearage_stopped job_arrearage_recovering job_finish
    Default value: not have
  --sys_enterprise_project_name
    optional    string    query    Parameter explanation: Enterprise project name Example: DLI
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --tags
    optional    string    query    Parameter explanation: tag list Example: key_zy1=zy01,AA=aa
    Constraints and limitations: A string that conforms to the key value pair format (such as' key=value ')
    Value range: not have
    Default value: not have
  --user_name
    optional    string    query    Parameter explanation: Username, can be used as a filtering criterion Example: ei_dlics_d00352431
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListFlinkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListFlinkJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "queue_name": "value",
    "root_job_id": 1,
    "show_detail": true,
    "status": "value",
    "sys_enterprise_project_name": "value",
    "tags": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "job_list": {
    "jobs": [
      {
        "create_time": 1578892414688,
        "desc": "",
        "duration": 0,
        "graph_editor_enabled": false,
        "has_savepoint": false,
        "job_id": 146,
        "job_type": "flink_sql_job",
        "name": "aaaaa",
        "root_id": -1,
        "status": "job_init",
        "status_desc": "",
        "user_name": ""
      }
    ],
    "total_count": 26
  },
  "message": "Job list queried."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.23001",
  "error_msg": "Job list query failed. The offset parameter is incorrect. Set the offset parameter to a value greater than or equal to 0."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
