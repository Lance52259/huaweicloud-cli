# CreateWorkflowExecutionsActions

This API can be used to stop or re-execute a workflow execution.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows/{{workflow_id}}/executions/{{execution_id}}/actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execution_id
    required    string    path    Workflow execution ID.
  --workflow_id
    required    string    path    Workflow ID.
  --action_name
    required    string    body    Operation name. Options:
    - **stop**
    - **rerun**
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
  --policies.rerun_steps.[N]
    optional    array<string>    body    Re-run steps.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateWorkflowExecutionsActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflowExecutionsActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_name": "stop",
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
    ],
    "policies": {
      "rerun_steps": [
        {}
      ]
    }
  },
  "path": {
    "execution_id": "value",
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateWorkflowExecutionsActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  created_at
    string    Creation time.
  name
    string    Workflow execution name.
  execution_id
    string    Workflow execution ID.
  description
    string    Workflow execution description.
  status
    string    Execution record status.
  workspace_id
    string    Workspace ID.
  workflow_id
    string    Workflow ID.
  workflow_name
    string    Workflow name. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  scene_id
    string    ID of a customized scenario.
  scene_name
    string    User-defined scenario name.
  steps_execution.[N].step_name
    string    Step name, which is unique in a DAG. A name is 1 to 64 characters long, starting with a letter and containing only letters, digits, spaces, underscores (_), and hyphens (-).
  steps_execution.[N].execution_name
    string    Execution record name.
  steps_execution.[N].name
    string    Combined name of the execution record and node.
  steps_execution.[N].uuid
    string    Unique ID. It is automatically generated when a node is created.
  steps_execution.[N].execution_uuid
    string    Execution Record UUID.
  steps_execution.[N].created_at
    string    Time when an execution task is created.
  steps_execution.[N].updated_at
    string    Time when an execution task is updated.
  steps_execution.[N].duration
    integer    Execution duration.
  steps_execution.[N].type
    string    Step type.
  steps_execution.[N].instance_id
    string    Instance ID.
  steps_execution.[N].status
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
  steps_execution.[N].inputs.[N].name
    string    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  steps_execution.[N].inputs.[N].type
    string    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  steps_execution.[N].inputs.[N].data
    object    Input data.
  steps_execution.[N].inputs.[N].value
    object    Input value.
  steps_execution.[N].outputs.[N].name
    string    Name of the output data.
  steps_execution.[N].outputs.[N].type
    string    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  steps_execution.[N].outputs.[N].config.{*}
    object    Output configuration.
  steps_execution.[N].step_uuid
    string    Unique step UUID.
  steps_execution.[N].properties.{*}
    object    Step properties.
  steps_execution.[N].events.[N]
    array<string>    Events occurred in a step.
  steps_execution.[N].error_info.error_code
    string    Error code.
  steps_execution.[N].error_info.error_message
    string    Error message.
  steps_execution.[N].policy.execution_policy
    string    Execution policy. The options are as follows:
    - retry: retry
    - stop: stop
    - continue: Continue running.
  steps_execution.[N].policy.use_cache
    boolean    Indicates whether the cache is used.
  steps_execution.[N].conditions_execution.result
    string    Execution result.
  steps_execution.[N].conditions_execution.metric_list.[N].key
    string    Metric key.
  steps_execution.[N].conditions_execution.metric_list.[N].value
    object    Metric value.
  steps_execution.[N].step_title
    string    Step title.
  steps_execution.[N].conditions.[N].type
    string    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  steps_execution.[N].conditions.[N].left
    object    Branch when the node execution condition is true.
  steps_execution.[N].conditions.[N].right
    object    Branch when the node execution condition is false.
  sub_graphs.[N].name
    string    Subgraph name.
  sub_graphs.[N].steps.[N]
    array<string>    Subgraph steps.
  duration
    string    Execution duration.
  events.[N]
    array<string>    Indicates the executed event.
  labels.[N]
    array<string>    Label set for an execution record.
  data_requirements.[N].name
    string    Name of the training data. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  data_requirements.[N].type
    string    Data source type. Options:
    - dataset: dataset
    - obs: OBS
    - swr: SWR
    - model_list: AI application list
    - label_task: labeling task
    - service: online service
  data_requirements.[N].conditions.[N].attribute
    string    Condition attribute, which is a field value of a parameter.
  data_requirements.[N].conditions.[N].operator
    string    Operation. Currently, only the equal operation is supported.
  data_requirements.[N].conditions.[N].value
    object    Value.
  data_requirements.[N].value.{*}
    object    Data value.
  data_requirements.[N].used_steps.[N]
    array<string>    Workflow steps using the data.
  data_requirements.[N].delay
    boolean    Delay.
  parameters.[N].name
    string    Name of a workflow configuration parameter. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  parameters.[N].type
    string    Parameter type. Enums:
    - **str**: string
    - **int**: integer
    - **bool**: Boolean
    - **float**: floating-point number
  parameters.[N].description
    string    Description of a workflow configuration parameter.
  parameters.[N].example
    object    This topic provides an example of workflow configuration parameters.
  parameters.[N].delay
    boolean    Indicates whether the input is delayed. The default value is No.
  parameters.[N].default
    object    Default value of the configuration parameter.
  parameters.[N].value
    object    Parameter value.
  parameters.[N].enum.[N]
    array<string>    Enumeration items of workflow configuration parameters.
  parameters.[N].used_steps.[N]
    array<string>    Workflow steps using this parameter.
  parameters.[N].format
    string    Data format.
  parameters.[N].constraint.{*}
    object    Constraints.
  policies.use_cache
    boolean    Indicates whether to use the cache.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2022-08-25T17:01:52.490825+08:00",
  "data_requirements": [
    {
      "conditions": [
        {
          "attribute": "model_name",
          "operator": "equal",
          "value": "model_test444444222222"
        }
      ],
      "delay": true,
      "name": "si_placeholder1",
      "type": "model_list",
      "used_steps": [
        "service_step"
      ]
    },
    {
      "conditions": [
        {
          "attribute": "model_name",
          "operator": "equal",
          "value": "model_test444444222222"
        },
        {
          "attribute": "envs",
          "operator": "equal",
          "value": {
            "infer_address": "$ref/consumptions/service_step/service_output/access_address"
          }
        }
      ],
      "delay": true,
      "name": "si_placeholder2",
      "type": "model_list",
      "used_steps": [
        "service_step2"
      ]
    }
  ],
  "description": "",
  "duration": 1,
  "events": [
    "2022-08-25 17:01:53 step service_step change status from init to wait_inputs"
  ],
  "execution_id": "4dd2a2f5-bde2-45dd-af6b-5e5d570118d1",
  "name": "execution-005",
  "parameters": [
    {
      "delay": true,
      "description": "Set how long the deployed service will stop in hours, where -1 means the service will always run",
      "format": "schedule",
      "name": "schedule_KZ27",
      "type": "int",
      "used_steps": [
        "service_step",
        "service_step2"
      ]
    },
    {
      "name": "placeholder_name",
      "type": "str",
      "used_steps": [
        "service_step",
        "service_step2"
      ],
      "value": "model_test4444"
    }
  ],
  "policies": {},
  "status": "running",
  "steps_execution": [
    {
      "created_at": "2022-08-25T17:01:52.500034+08:00",
      "duration": 1,
      "events": [
        "2022-08-25 17:01:53 change status from init to wait_inputs"
      ],
      "policy": {},
      "status": "wait_inputs",
      "step_name": "service_step",
      "step_title": "service_step",
      "uuid": "54979c30-cc48-4eaa-8b0f-b6eb6e000bb5"
    }
  ],
  "workflow_id": "bd0ac50e-69b1-4d20-ae38-abb221084fc6",
  "workflow_name": "workflow-service-infer",
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
