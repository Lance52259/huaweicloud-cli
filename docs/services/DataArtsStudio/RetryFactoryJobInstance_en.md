# RetryFactoryJobInstance

Job instances and upstream and downstream job instances can be rerun.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/jobs/{{job_name}}/instances/retry`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --job_name
    required    string    path    job name
  --retry_location
    required    string    body    Rerun the starting position, with values including firstNode, errNode, and specified Node.
  --retry_task_version
    required    string    body    The job parameters used have values of original-vversion and current version.
  --begin_time
    optional    integer    body    The start time of the instance is valid when the current job and its upstream and downstream job instance types are rerun.
  --concurrent
    optional    integer    body    Parallelism, this parameter is valid when the current job and its upstream and downstream job instance types are rerun, with a default value of 1 and a range of values from 1 to 128.
  --end_time
    optional    integer    body    The end time of the instance is valid when the current job and its upstream and downstream job instance types are rerun.
  --ignore_obs_monitor
    optional    boolean    body    Whether to ignore OBS listening, default to true.
  --jobs.[N].job_name
    optional    string    body    The name of the rerun job.
  --jobs.[N].workspace_id
    optional    string    body    workspace id
  --node_name
    optional    string    body    Node Name.
  --task_retrys.[N].job_id
    optional    integer    body    Job ID, the job ID of the current rerun instance.
  --task_retrys.[N].plan_time
    optional    integer    body    Instance plan time, 13 bit timestamp, it can be obtained through the query job instance list interface.
  --task_retrys.[N].submit_time
    optional    integer    body    Instance submission time, 13 digit timestamp, it can be obtained through the query job instance list interface.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio RetryFactoryJobInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio RetryFactoryJobInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "begin_time": 0,
    "concurrent": 0,
    "end_time": 0,
    "ignore_obs_monitor": true,
    "jobs": [
      {
        "job_name": "string",
        "workspace_id": "string"
      }
    ],
    "node_name": "string",
    "retry_location": "errorNode",
    "retry_task_version": "original_version",
    "task_retrys": [
      {
        "job_id": 917567,
        "plan_time": 1732601580000,
        "submit_time": 1732239754684
      }
    ]
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio RetryFactoryJobInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.1000",
  "error_msg": "Failed to find the job."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
