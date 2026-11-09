# UpdateWorkflowExecution

This API is used to update a workflow execution by ID.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/workflows/{{workflow_id}}/executions/{{execution_id}}`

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
  --created_at
    optional    string    body    Creation time.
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
  --description
    optional    string    body    Workflow execution description.
  --duration
    optional    string    body    Execution duration.
  --events.[N]
    optional    array<string>    body    Indicates the executed event.
  --execution_id
    optional    string    body    Workflow execution ID.
  --labels.[N]
    optional    array<string>    body    Label set for an execution record.
  --name
    optional    string    body    Workflow execution name.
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
  --policies.use_cache
    optional    boolean    body    Indicates whether to use the cache.
  --scene_id
    optional    string    body    ID of a customized scenario.
  --scene_name
    optional    string    body    User-defined scenario name.
  --status
    optional    string    body    Execution record status.
  --steps_execution.[N].conditions.[N].left
    optional    object    body    Branch when the node execution condition is true.
  --steps_execution.[N].conditions.[N].right
    optional    object    body    Branch when the node execution condition is false.
  --steps_execution.[N].conditions.[N].type
    optional    string    body    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  --steps_execution.[N].conditions_execution.metric_list.[N].key
    optional    string    body    Metric key.
  --steps_execution.[N].conditions_execution.metric_list.[N].value
    optional    object    body    Metric value.
  --steps_execution.[N].conditions_execution.result
    optional    string    body    Execution result.
  --steps_execution.[N].duration
    optional    integer    body    Execution duration.
  --steps_execution.[N].error_info.error_code
    optional    string    body    Error code.
  --steps_execution.[N].error_info.error_message
    optional    string    body    Error message.
  --steps_execution.[N].events.[N]
    optional    array<string>    body    Events occurred in a step.
  --steps_execution.[N].inputs.[N].data
    optional    object    body    Input data.
  --steps_execution.[N].inputs.[N].name
    optional    string    body    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  --steps_execution.[N].inputs.[N].type
    optional    string    body    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  --steps_execution.[N].inputs.[N].value
    optional    object    body    Input value.
  --steps_execution.[N].instance_id
    optional    string    body    Instance ID.
  --steps_execution.[N].outputs.[N].config.{*}
    optional    object    body    Output configuration.
  --steps_execution.[N].outputs.[N].name
    optional    string    body    Name of the output data.
  --steps_execution.[N].outputs.[N].type
    optional    string    body    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  --steps_execution.[N].policy.execution_policy
    optional    string    body    Execution policy. The options are as follows:
    - retry: retry
    - stop: stop
    - continue: Continue running.
  --steps_execution.[N].policy.use_cache
    optional    boolean    body    Indicates whether the cache is used.
  --steps_execution.[N].properties.{*}
    optional    object    body    Step properties.
  --steps_execution.[N].status
    optional    string    body    Step execution status. Enums:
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
  --steps_execution.[N].step_name
    optional    string    body    Step name, which is unique in a DAG. A name is 1 to 64 characters long, starting with a letter and containing only letters, digits, spaces, underscores (_), and hyphens (-).
  --steps_execution.[N].step_title
    optional    string    body    Step title.
  --steps_execution.[N].step_uuid
    optional    string    body    Unique step UUID.
  --steps_execution.[N].type
    optional    string    body    Step type.
  --sub_graphs.[N].name
    optional    string    body    Subgraph name.
  --sub_graphs.[N].steps.[N]
    optional    array<string>    body    Subgraph steps.
  --workflow_id
    optional    string    body    Workflow ID.
  --workflow_name
    optional    string    body    Workflow name. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --workspace_id
    optional    string    body    Workspace ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateWorkflowExecution --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateWorkflowExecution --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "created_at": "string",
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
    "description": "string",
    "duration": "string",
    "events": [
      {}
    ],
    "execution_id": "string",
    "labels": [
      {}
    ],
    "name": "string",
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
      "use_cache": true
    },
    "scene_id": "string",
    "scene_name": "string",
    "status": "string",
    "steps_execution": [
      {
        "conditions": [
          {
            "left": {},
            "right": {},
            "type": "string"
          }
        ],
        "conditions_execution": {
          "metric_list": [
            {
              "key": "string",
              "value": {}
            }
          ],
          "result": "string"
        },
        "duration": 1000,
        "error_info": {
          "error_code": "string",
          "error_message": "string"
        },
        "events": [
          {}
        ],
        "inputs": [
          {
            "data": {
              "dataset_id": "0id4B4KncfMOALhLk9y",
              "version_id": "fjnFcNxLkZzocqW8VlK"
            },
            "name": "training_set",
            "type": "**dataset**: dataset",
            "value": {}
          }
        ],
        "instance_id": "string",
        "outputs": [
          {
            "config": {
              "{*}": "value"
            },
            "name": "processed_dataset",
            "type": "obs"
          }
        ],
        "policy": {
          "execution_policy": "string",
          "use_cache": true
        },
        "properties": {
          "{*}": "value"
        },
        "status": "init",
        "step_name": "MyStep",
        "step_title": "string",
        "step_uuid": "string",
        "type": "training_job"
      }
    ],
    "sub_graphs": [
      {
        "name": "string",
        "steps": [
          {}
        ]
      }
    ],
    "workflow_id": "string",
    "workflow_name": "string",
    "workspace_id": "string"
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
hcloud ModelArts UpdateWorkflowExecution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "created_at": "2022-06-16T23:12:48.458022+08:00",
  "data_requirements": [
    {
      "conditions": [
        {
          "attribute": "object_type",
          "operator": "equal",
          "value": "directory"
        }
      ],
      "name": "model_input",
      "type": "obs",
      "used_steps": [
        "model_step"
      ],
      "value": {
        "object_type": [
          "DIRECTORY"
        ],
        "obs_url": "/test-crq/train_output/"
      }
    },
    {
      "conditions": [
        {
          "attribute": "model_name",
          "operator": "equal",
          "value": "lh-xh"
        }
      ],
      "delay": true,
      "name": "service_model",
      "type": "model_list",
      "used_steps": [
        "service_step"
      ]
    }
  ],
  "description": "",
  "duration": 204,
  "events": [
    "2022-06-16 23:12:49 step model_step change status from init to creating",
    "2022-06-16 23:12:51 step model_step change status from creating to created",
    "2022-06-16 23:12:51 step model_step change status from created to running",
    "2022-06-16 23:13:05 step model_step change status from running to completed",
    "2022-06-16 23:13:06 step service_step change status from init to wait_inputs",
    "2022-06-16 23:16:13 step service_step change status from wait_inputs to stopped"
  ],
  "execution_id": "fa412c98-6d94-42a2-891a-99cd1da93916",
  "name": "execution-056",
  "parameters": [
    {
      "delay": true,
      "description": "Set how long the deployed service will stop in hours, where -1 means the service will always run",
      "format": "schedule",
      "name": "schedule_d5sm",
      "type": "int",
      "used_steps": [
        "service_step"
      ]
    }
  ],
  "policies": {},
  "status": "stopped",
  "steps_execution": [
    {
      "created_at": "2022-06-16T23:12:48.466906+08:00",
      "duration": 17,
      "events": [
        "2022-06-16 23:12:49 change status from init to creating",
        "2022-06-16 23:12:51 change status from creating to created",
        "2022-06-16 23:12:51 change status from created to running",
        "2022-06-16 23:13:05 change status from running to completed"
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
      "instance_id": "{\"model_id\":\"7d795a48-e646-43b0-b4cb-759454acaf2b\"}",
      "outputs": [
        {
          "config": {
            "model_id": "7d795a48-e646-43b0-b4cb-759454acaf2b"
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
      "uuid": "5e8456bd-35ff-4cc9-9624-935c37dabe47"
    },
    {
      "created_at": "2022-06-16T23:13:05.620354+08:00",
      "duration": 1,
      "events": [
        "2022-06-16 23:13:06 change status from init to wait_inputs",
        "2022-06-16 23:16:13 change status from wait_inputs to stopped"
      ],
      "policy": {},
      "status": "stopped",
      "step_name": "service_step",
      "step_title": "service install",
      "uuid": "9b452016-cc7b-4bfe-snt9-f9d53dcb4cc1"
    }
  ],
  "workflow_id": "f1642618-43eb-4ab1-a0b1-9cc584182c60",
  "workflow_name": "workflow_model_service_no_modify_xiahou_copy",
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
