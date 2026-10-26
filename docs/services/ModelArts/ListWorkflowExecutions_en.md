# ListWorkflowExecutions

Obtain workflow execution records.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/{{workflow_id}}/executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --labels
    optional    string    query    Recorded execution labels.
  --limit
    optional    string    query    Limit for the maximum number of records that can be obtained at a time. For example, to obtain 20 to 29 records, set **offset** to **20** and **limit** to **10**.
  --offset
    optional    string    query    Offset for the maximum number of records that can be obtained at a time. For example, to obtain 20 to 29 records, set **offset** to **20** and **limit** to **10**.
  --order
    optional    string    query    Sorting order. This field must be used with **sort_by**.
    The default value is **desc**.
    Enums:
    - **asc**: Returned results are ranked in ascending order.
    - **desc**: Returned results are ranked in descending order.
  --scene_id
    optional    string    query    Scenario ID.
  --sort_by
    optional    string    query    Sorting field. For example, if **sort_by** is set to **create_time**, items are sorted by creation time.
  --status
    optional    string    query    Execution record status.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListWorkflowExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListWorkflowExecutions --skeleton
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
    "labels": "value",
    "limit": "value",
    "offset": "value",
    "order": "value",
    "scene_id": "value",
    "sort_by": "value",
    "status": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListWorkflowExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  count
    integer    Number of returned records.
  items.[N].created_at
    string    Creation time.
  items.[N].name
    string    Workflow execution name.
  items.[N].execution_id
    string    Workflow execution ID.
  items.[N].description
    string    Workflow execution description.
  items.[N].status
    string    Execution record status.
  items.[N].workspace_id
    string    Workspace ID.
  items.[N].workflow_id
    string    Workflow ID.
  items.[N].workflow_name
    string    Workflow name. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  items.[N].scene_id
    string    ID of a customized scenario.
  items.[N].scene_name
    string    User-defined scenario name.
  items.[N].steps_execution.[N].step_name
    string    Step name, which is unique in a DAG. A name is 1 to 64 characters long, starting with a letter and containing only letters, digits, spaces, underscores (_), and hyphens (-).
  items.[N].steps_execution.[N].execution_name
    string    Execution record name.
  items.[N].steps_execution.[N].name
    string    Combined name of the execution record and node.
  items.[N].steps_execution.[N].uuid
    string    Unique ID. It is automatically generated when a node is created.
  items.[N].steps_execution.[N].execution_uuid
    string    Execution Record UUID.
  items.[N].steps_execution.[N].created_at
    string    Time when an execution task is created.
  items.[N].steps_execution.[N].updated_at
    string    Time when an execution task is updated.
  items.[N].steps_execution.[N].duration
    integer    Execution duration.
  items.[N].steps_execution.[N].type
    string    Step type.
  items.[N].steps_execution.[N].instance_id
    string    Instance ID.
  items.[N].steps_execution.[N].status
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
  items.[N].steps_execution.[N].inputs.[N].name
    string    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  items.[N].steps_execution.[N].inputs.[N].type
    string    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  items.[N].steps_execution.[N].inputs.[N].data
    object    Input data.
  items.[N].steps_execution.[N].inputs.[N].value
    object    Input value.
  items.[N].steps_execution.[N].outputs.[N].name
    string    Name of the output data.
  items.[N].steps_execution.[N].outputs.[N].type
    string    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  items.[N].steps_execution.[N].outputs.[N].config.{*}
    object    Output configuration.
  items.[N].steps_execution.[N].step_uuid
    string    Unique step UUID.
  items.[N].steps_execution.[N].properties.{*}
    object    Step properties.
  items.[N].steps_execution.[N].events.[N]
    array<string>    Events occurred in a step.
  items.[N].steps_execution.[N].error_info.error_code
    string    Error code.
  items.[N].steps_execution.[N].error_info.error_message
    string    Error message.
  items.[N].steps_execution.[N].policy.execution_policy
    string    Execution policy. The options are as follows:
    - retry: retry
    - stop: stop
    - continue: Continue running.
  items.[N].steps_execution.[N].policy.use_cache
    boolean    Indicates whether the cache is used.
  items.[N].steps_execution.[N].conditions_execution.result
    string    Execution result.
  items.[N].steps_execution.[N].conditions_execution.metric_list.[N].key
    string    Metric key.
  items.[N].steps_execution.[N].conditions_execution.metric_list.[N].value
    object    Metric value.
  items.[N].steps_execution.[N].step_title
    string    Step title.
  items.[N].steps_execution.[N].conditions.[N].type
    string    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  items.[N].steps_execution.[N].conditions.[N].left
    object    Branch when the node execution condition is true.
  items.[N].steps_execution.[N].conditions.[N].right
    object    Branch when the node execution condition is false.
  items.[N].sub_graphs.[N].name
    string    Subgraph name.
  items.[N].sub_graphs.[N].steps.[N]
    array<string>    Subgraph steps.
  items.[N].duration
    string    Execution duration.
  items.[N].events.[N]
    array<string>    Indicates the executed event.
  items.[N].labels.[N]
    array<string>    Label set for an execution record.
  items.[N].data_requirements.[N].name
    string    Name of the training data. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  items.[N].data_requirements.[N].type
    string    Data source type. Options:
    - dataset: dataset
    - obs: OBS
    - swr: SWR
    - model_list: AI application list
    - label_task: labeling task
    - service: online service
  items.[N].data_requirements.[N].conditions.[N].attribute
    string    Condition attribute, which is a field value of a parameter.
  items.[N].data_requirements.[N].conditions.[N].operator
    string    Operation. Currently, only the equal operation is supported.
  items.[N].data_requirements.[N].conditions.[N].value
    object    Value.
  items.[N].data_requirements.[N].value.{*}
    object    Data value.
  items.[N].data_requirements.[N].used_steps.[N]
    array<string>    Workflow steps using the data.
  items.[N].data_requirements.[N].delay
    boolean    Delay.
  items.[N].parameters.[N].name
    string    Name of a workflow configuration parameter. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  items.[N].parameters.[N].type
    string    Parameter type. Enums:
    - **str**: string
    - **int**: integer
    - **bool**: Boolean
    - **float**: floating-point number
  items.[N].parameters.[N].description
    string    Description of a workflow configuration parameter.
  items.[N].parameters.[N].example
    object    This topic provides an example of workflow configuration parameters.
  items.[N].parameters.[N].delay
    boolean    Indicates whether the input is delayed. The default value is No.
  items.[N].parameters.[N].default
    object    Default value of the configuration parameter.
  items.[N].parameters.[N].value
    object    Parameter value.
  items.[N].parameters.[N].enum.[N]
    array<string>    Enumeration items of workflow configuration parameters.
  items.[N].parameters.[N].used_steps.[N]
    array<string>    Workflow steps using this parameter.
  items.[N].parameters.[N].format
    string    Data format.
  items.[N].parameters.[N].constraint.{*}
    object    Constraints.
  items.[N].policies.use_cache
    boolean    Indicates whether to use the cache.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
    {
      "created_at": "2022-06-17T17:08:16.91019+08:00",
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
          ],
          "value": {
            "model_list": [
              {
                "envs": {},
                "instance_count": 1,
                "model_id": "253aba02-4bd6-4f64-8d37-66022ae7af4d",
                "model_name": "lh-xh",
                "model_version": "0.0.62",
                "specification": "modelarts.vm.ai1",
                "weight": 100
              }
            ]
          }
        }
      ],
      "description": "",
      "duration": 11852428,
      "events": [
        "2022-06-17 17:08:17 step model_step change status from init to creating",
        "2022-06-17 17:08:19 step model_step change status from creating to created",
        "2022-06-17 17:08:20 step model_step change status from created to running",
        "2022-06-17 17:08:33 step model_step change status from running to completed",
        "2022-06-17 17:08:34 step service_step change status from init to wait_inputs",
        "2022-06-18 16:16:58 step service_step change status from wait_inputs to creating",
        "2022-06-18 16:17:01 step service_step change status from creating to created",
        "2022-06-18 16:17:02 step service_step change status from created to running",
        "2022-06-18 16:19:03 step service_step change status from running to completed"
      ],
      "execution_id": "918cd9bd-62dd-4179-b5f0-773dd7184a56",
      "name": "execution-064",
      "parameters": [
        {
          "delay": true,
          "description": "Set how long the deployed service will stop in hours, where -1 means the service will always run",
          "format": "schedule",
          "name": "schedule_d5sm",
          "type": "int",
          "used_steps": [
            "service_step"
          ],
          "value": -1
        }
      ],
      "policies": {},
      "status": "completed",
      "steps_execution": [
        {
          "created_at": "2022-06-17T17:08:16.920281+08:00",
          "duration": 16,
          "events": [
            "2022-06-17 17:08:17 change status from init to creating",
            "2022-06-17 17:08:19 change status from creating to created",
            "2022-06-17 17:08:20 change status from created to running",
            "2022-06-17 17:08:33 change status from running to completed"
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
          "instance_id": "{\"model_id\":\"253aba02-4bd6-4f64-8d37-66022ae7af4d\"}",
          "outputs": [
            {
              "config": {
                "model_id": "253aba02-4bd6-4f64-8d37-66022ae7af4d"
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
          "uuid": "d6148a4a-4a5e-47a3-bc90-3183905b4941"
        },
        {
          "created_at": "2022-06-17T17:08:33.038184+08:00",
          "duration": 83430,
          "events": [
            "2022-06-17 17:08:34 change status from init to wait_inputs",
            "2022-06-18 16:16:58 change status from wait_inputs to creating",
            "2022-06-18 16:17:01 change status from creating to created",
            "2022-06-18 16:17:02 change status from created to running",
            "2022-06-18 16:19:03 change status from running to completed"
          ],
          "inputs": [
            {
              "data": "$ref/data_requirements/service_model",
              "name": "service_input",
              "type": "model_list",
              "value": {
                "model_list": [
                  {
                    "envs": {},
                    "instance_count": 1,
                    "model_id": "253aba02-4bd6-4f64-8d37-66022ae7af4d",
                    "model_name": "lh-xh",
                    "model_version": "0.0.62",
                    "specification": "modelarts.vm.ai1",
                    "weight": 100
                  }
                ]
              }
            }
          ],
          "instance_id": {
            "service_id": "81f22d60-5488-4e3d-bba9-08c812ae84b0",
            "status": "",
            "type": "deploy",
            "update_time": 0
          },
          "outputs": [
            {
              "config": {
                "service_id": "81f22d60-5488-4e3d-bba9-08c812ae84b0"
              },
              "name": "service_output",
              "type": "service"
            }
          ],
          "policy": {},
          "properties": {
            "infer_type": "real-time",
            "schedule": -1
          },
          "status": "completed",
          "step_name": "service_step",
          "step_title": "service install",
          "uuid": "b34b2b54-eb70-4c7f-a92d-05f849d8c39a"
        }
      ],
      "workflow_id": "f1642618-43eb-4ab1-a0b1-9cc584182c60",
      "workflow_name": "workflow_model_service_no_modify_xiahou_copy",
      "workspace_id": "0"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
