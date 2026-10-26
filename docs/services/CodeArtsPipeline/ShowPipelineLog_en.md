# ShowPipelineLog

Query pipeline logs

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/jobs/{{job_run_id}}/steps/{{step_run_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_run_id
    required    string    path    Pipeline job run ID
  --pipeline_id
    required    string    path    Pipeline ID
  --pipeline_run_id
    required    string    path    Pipeline running instance ID
  --step_run_id
    required    string    path    Pipeline step run ID
  --limit
    required    integer    body    **Parameter description**:
    Maximum number of log lines.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sort
    required    string    body    **Definition:**
    Sorting rule.
    **Constraints**:
    N/A
    **Value range**:
    - **asc**: by sorting field in ascending order.
    - **desc**: by sorting field in descending order.
    **Default value**:
    N/A
  --end_offset
    optional    integer    body    **Parameter description**:
    Log end offset.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --level
    optional    string    body    **Parameter description**:
    Log level.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --offset
    optional    integer    body    **Parameter description**:
    Log offset. Used only when querying Jenkins logs. In other scenarios, use **start_offset** and **end_offset**.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --start_offset
    optional    integer    body    **Parameter description**:
    Log start offset.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ShowPipelineLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ShowPipelineLog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_offset": 1,
    "level": "value",
    "limit": 1,
    "offset": 1,
    "sort": "value",
    "start_offset": 1
  },
  "path": {
    "job_run_id": "value",
    "pipeline_id": "value",
    "pipeline_run_id": "value",
    "project_id": "value",
    "step_run_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ShowPipelineLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_offset": "25705",
  "has_more": false,
  "location": "jenkins",
  "log": "[2023/11/24 21:49:32.198 GMT+08:00] [INFO] [real_stage:ExecuteShell] : This step is started.\n[2023/11/24 21:49:32.201 GMT+08:00] [INFO] [real_stage:ExecuteShell] : ================== start to do VmExecutionStep ==================\n[2023/11/24 21:49:32.207 GMT+08:00] [INFO] [real_stage:ExecuteShell] : [frame] start to send status data to service.\n[2023/11/24 21:49:32.225 GMT+08:00] [INFO] [real_stage:ExecuteShell] : [frame] finish to save status data to service.\n[2023/11/24 21:49:32.777 GMT+08:00] [INFO] [real_stage:ExecuteShell] : slave arch: amd64\n[2023/11/24 21:49:33.330 GMT+08:00] [INFO] [real_stage:ExecuteShell] : download file result: SUCCESS\n[2023/11/24 21:49:36.547 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== flow agent launched in [octopus_container] ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== use env job loader ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] start to do status callback\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] successfully callback to flow service\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] step begin: [1/1]-[ExecuteShell]\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] start to use official executor [official_shell_plugin]\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] ###############################@@@ 【step start】 @@@###############################\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== start to use script executor ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== start to execute shell pre function [make temp dir] ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== shell pre function [make temp dir] current temp dir:[/data/workspace/6ce8600f396c4d5ba5290201ba9fd762/7a1a7bb1b5e74d1c944d8b8971621033] ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== end to execute shell pre function [make temp dir] successfully ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== start to execute custom shell ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] 1\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== finish to use script executor with status success ===========\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] ################################@@@ 【step end】 @@@################################\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] finish to use official executor\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] step ExecuteShell succeed. \n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] start to do data callback with context:[{1eaa92ecea2a42cab78e5269963a48c1 6ce8600f396c4d5ba5290201ba9fd762 7a1a7bb1b5e74d1c944d8b8971621033      0}]\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] successfully callback to flow service\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] current step, duration time: [0.030766842]\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] start to do status callback\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] successfully callback to flow service\n[2023/11/24 21:49:36.548 GMT+08:00] [2023-11-24 21:49:36] [INFO] =========== flow agent end ===========\n[2023/11/24 21:49:36.563 GMT+08:00] [INFO] [real_stage:ExecuteShell] : [frame] start to send status data to service.\n[2023/11/24 21:49:36.563 GMT+08:00] [INFO] [real_stage:ExecuteShell] : This step is completed.\n",
  "start_offset": "6132",
  "step_run_id": "7a1a7bb1b5e74d1c944d8b8971621033"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
