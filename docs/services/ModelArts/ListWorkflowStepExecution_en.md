# ListWorkflowStepExecution

Retrieves the execution status of all steps in the specified workflow.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/{{workflow_id}}/step-executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --limit
    optional    integer    query    Number of returned data entries.
  --offset
    optional    integer    query    Offset of a data entry.
  --order
    optional    string    query    instance order
  --sort_by
    optional    string    query    Sorting field. For example, if **sort_by** is set to **create_time**, items are sorted by creation time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListWorkflowStepExecution --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListWorkflowStepExecution --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListWorkflowStepExecution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Description**: Total number of step executions.
    **Value range**: N/A.
  count
    integer    **Description**: Number of step executions returned.
    **Value range**: N/A.
  items.[N].step_name
    string    Step name, which is unique in a DAG. A name is 1 to 64 characters long, starting with a letter and containing only letters, digits, spaces, underscores (_), and hyphens (-).
  items.[N].execution_name
    string    Execution record name.
  items.[N].name
    string    Combined name of the execution record and node.
  items.[N].uuid
    string    Unique ID. It is automatically generated when a node is created.
  items.[N].execution_uuid
    string    Execution Record UUID.
  items.[N].created_at
    string    Time when an execution task is created.
  items.[N].updated_at
    string    Time when an execution task is updated.
  items.[N].duration
    integer    Execution duration.
  items.[N].type
    string    Step type.
  items.[N].instance_id
    string    Instance ID.
  items.[N].status
    string    Step execution status. Enums:
    - **init**: The step is initialized.
    - **wait_inputs**: The step execution is waiting for input.
    - **pending**: The step execution is pending.
     - **creating**: The step execution is being created.
    - **created**: The step execution is created.
    - **create_failed**: The step execution fails to be created.
    - **running**: The step is being executed.
    - **stopping**: Executing the step is being stopped.
    - **stopped**: Executing the step is stopped.
    - **timeout**: The execution timed out.
    - **completed**: The step execution is completed.
    - **failed**: The step execution failed.
    - **hold**: The step execution is held.
    - **skipped**: The step execution is skipped.
  items.[N].inputs.[N].name
    string    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  items.[N].inputs.[N].type
    string    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  items.[N].inputs.[N].data
    object    Input data.
  items.[N].inputs.[N].value
    object    Input value.
  items.[N].outputs.[N].name
    string    Name of the output data.
  items.[N].outputs.[N].type
    string    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  items.[N].outputs.[N].config.{*}
    object    Output configuration.
  items.[N].step_uuid
    string    Unique step UUID.
  items.[N].properties.{*}
    object    Step properties.
  items.[N].events.[N]
    array<string>    Events occurred in a step.
  items.[N].error_info.error_code
    string    Error code.
  items.[N].error_info.error_message
    string    Error message.
  items.[N].policy.execution_policy
    string    Execution policy. The options are as follows:
    - retry: retry
    - stop: stop
    - continue: Continue running.
  items.[N].policy.use_cache
    boolean    Indicates whether the cache is used.
  items.[N].conditions_execution.result
    string    Execution result.
  items.[N].conditions_execution.metric_list.[N].key
    string    Metric key.
  items.[N].conditions_execution.metric_list.[N].value
    object    Metric value.
  items.[N].step_title
    string    Step title.
  items.[N].conditions.[N].type
    string    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  items.[N].conditions.[N].left
    object    Branch when the node execution condition is true.
  items.[N].conditions.[N].right
    object    Branch when the node execution condition is false.
  default_order
    string    **Description**: Default sorting order.
    **Value range**: N/A.
  compare_columns.parameters.[N]
    array<string>    **Description**: Parameter fields.
  compare_columns.metrics.[N]
    array<string>    **Description**: Metric fields.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compare_columns": {},
  "count": 1,
  "default_order": "asc",
  "items": [
    {
      "created_at": "2022-04-22T10:29:50.313039+08:00",
      "duration": 188,
      "events": [
        "2022-04-22 10:29:51 change status from init to creating",
        "2022-04-22 10:29:52 change status from creating to created",
        "2022-04-22 10:29:53 change status from created to running",
        "2022-04-22 10:32:58 change status from running to completed"
      ],
      "execution_name": "execution-001",
      "execution_uuid": "f3007ba2-b70d-4dc9-9282-b9c17919c32d",
      "instance_id": "{\"job_id\":\"0fd1b230-f737-4ffc-a778-d252a889846b\"}",
      "name": "execution-001-training_job",
      "policy": {},
      "properties": {
        "algorithm": {
          "code_dir": "/automation-use-only/Original/TrainJob/TrainJob-v2/tensorflow2.1_cuda_10.1/06-CIFAR-VGG/",
          "command": "/home/ma-user/anaconda3/envs/TensorFlow-2.1/bin/python /home/ma-user/modelarts/user-job-dir/06-CIFAR-VGG/main1.py",
          "engine": {
            "image_url": "ei_modelarts_y00218826_05/tensorflow_2_1:train-tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64-roma-20211104202338-f258e59"
          }
        },
        "kind": "job",
        "metadata": {
          "name": "workflow-bfd177f267754f0486148acd684b8363",
          "workspace_id": "0"
        },
        "spec": {
          "resource": {
            "flavor_id": "modelarts.vm.cpu.8u",
            "node_count": 1,
            "policy": "regular"
          }
        }
      },
      "status": "completed",
      "step_name": "training_job",
      "step_title": "job_swr",
      "updated_at": "2022-04-22T10:32:58.485862+08:00",
      "uuid": "af6f746f-41c7-43e9-aecc-fced74f2062a"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
