# CreateWorkflowStepExecutionsActions

This API can be used to retry, stop, and continue workflow StepExecution.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows/{{workflow_id}}/executions/{{execution_id}}/step-executions/{{step_execution_id}}/actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execution_id
    required    string    path    Workflow execution ID.
  --step_execution_id
    required    string    path    Execution ID of a step in a workflow.
  --workflow_id
    required    string    path    Workflow ID.
  --action_name
    required    string    body    Operation name. Options:
    - **retry**
    - **stop**
    - **continue**
  --data_requirements.[N].conditions.[N].attribute
    optional    string    body    Condition attribute, which is a field value of a parameter.
  --data_requirements.[N].conditions.[N].operator
    optional    string    body    Operation. Currently, only the equal operation is supported.
  --data_requirements.[N].conditions.[N].value
    optional    object    body    Value.
  --data_requirements.[N].delay
    optional    boolean    body    Delay.
  --data_requirements.[N].name
    optional    string    body    Name of the training data. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --data_requirements.[N].type
    optional    string    body    Data source type. Options:
    - dataset: dataset
    - obs: OBS
    - swr: SWR
    - model_list: AI application list
    - label_task: labeling task
    - service: online service
  --data_requirements.[N].used_steps.[N]
    optional    array<string>    body    Workflow steps using the data.
  --data_requirements.[N].value.{*}
    optional    object    body    Data value.
  --parameters.[N].constraint.{*}
    optional    object    body    Constraints.
  --parameters.[N].default
    optional    object    body    Default value of the configuration parameter.
  --parameters.[N].delay
    optional    boolean    body    Indicates whether the input is delayed. The default value is No.
  --parameters.[N].description
    optional    string    body    Description of a workflow configuration parameter.
  --parameters.[N].enum.[N]
    optional    array<string>    body    Enumeration items of workflow configuration parameters.
  --parameters.[N].example
    optional    object    body    This topic provides an example of workflow configuration parameters.
  --parameters.[N].format
    optional    string    body    Data format.
  --parameters.[N].name
    optional    string    body    Name of a workflow configuration parameter. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --parameters.[N].type
    optional    string    body    Parameter type. Enums:
    - **str**: string
    - **int**: integer
    - **bool**: Boolean
    - **float**: floating-point number
  --parameters.[N].used_steps.[N]
    optional    array<string>    body    Workflow steps using this parameter.
  --parameters.[N].value
    optional    object    body    Parameter value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateWorkflowStepExecutionsActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflowStepExecutionsActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_name": "**retry**",
    "data_requirements": [
      {
        "conditions": [
          {
            "attribute": "string",
            "operator": "string",
            "value": {}
          }
        ],
        "delay": true,
        "name": "eval_dataset",
        "type": "dataset",
        "used_steps": [
          {}
        ],
        "value": {
          "{*}": "value"
        }
      }
    ],
    "parameters": [
      {
        "constraint": {
          "{*}": "value"
        },
        "default": "c5cbaab2-c54b-453d-a898-5583eda0a8e5",
        "delay": true,
        "description": "Algorithm ID",
        "enum": [
          {}
        ],
        "example": "c5cbaab2-c54b-453d-a898-5583eda0a8e5",
        "format": "string",
        "name": "training_algo_id",
        "type": "str",
        "used_steps": [
          {}
        ],
        "value": "c5cbaab2-c54b-453d-a898-5583eda0a8e5"
      }
    ]
  },
  "path": {
    "execution_id": "value",
    "project_id": "value",
    "step_execution_id": "value",
    "workflow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateWorkflowStepExecutionsActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  step_name
    string    Step name, which is unique in a DAG. A name is 1 to 64 characters long, starting with a letter and containing only letters, digits, spaces, underscores (_), and hyphens (-).
  execution_name
    string    Execution record name.
  name
    string    Combined name of the execution record and node.
  uuid
    string    Unique ID. It is automatically generated when a node is created.
  execution_uuid
    string    Execution Record UUID.
  created_at
    string    Time when an execution task is created.
  updated_at
    string    Time when an execution task is updated.
  duration
    integer    Execution duration.
  type
    string    Step type.
  instance_id
    string    Instance ID.
  status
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
  inputs.[N].name
    string    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  inputs.[N].type
    string    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  inputs.[N].data
    object    Input data.
  inputs.[N].value
    object    Input value.
  outputs.[N].name
    string    Name of the output data.
  outputs.[N].type
    string    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  outputs.[N].config.{*}
    object    Output configuration.
  step_uuid
    string    Unique step UUID.
  properties.{*}
    object    Step properties.
  events.[N]
    array<string>    Events occurred in a step.
  error_info.error_code
    string    Error code.
  error_info.error_message
    string    Error message.
  policy.execution_policy
    string    Execution policy. The options are as follows:
    - retry: retry
    - stop: stop
    - continue: Continue running.
  policy.use_cache
    boolean    Indicates whether the cache is used.
  conditions_execution.result
    string    Execution result.
  conditions_execution.metric_list.[N].key
    string    Metric key.
  conditions_execution.metric_list.[N].value
    object    Metric value.
  step_title
    string    Step title.
  conditions.[N].type
    string    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  conditions.[N].left
    object    Branch when the node execution condition is true.
  conditions.[N].right
    object    Branch when the node execution condition is false.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2022-11-01T21:36:04.310635+08:00",
  "duration": 15,
  "events": [
    "2022-11-01 21:36:05 change status from init to creating",
    "2022-11-01 21:36:09 change status from creating to created",
    "2022-11-01 21:36:09 change status from created to running",
    "2022-11-01 21:36:19 change status from running to completed"
  ],
  "inputs": [
    {
      "data": "$ref/data_requirements/model_input",
      "name": "model_input",
      "type": "obs",
      "value": {
        "object_type": [
          "DIRECTORY"
        ],
        "obs_url": "/test-crq/train_output/"
      }
    }
  ],
  "instance_id": "{\"model_id\":\"6fe56a95-e7f1-4388-b207-c80684af0cb8\"}",
  "outputs": [
    {
      "config": {
        "model_id": "6fe56a95-e7f1-4388-b207-c80684af0cb8"
      },
      "name": "model_output",
      "type": "model"
    }
  ],
  "policy": {},
  "properties": {
    "model_name": "lh-xh",
    "model_type": "TensorFlow"
  },
  "status": "completed",
  "step_name": "model_step",
  "step_title": "model release",
  "uuid": "2f7ad04a-60cb-4f1c-96fd-dfc9cf96363b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
