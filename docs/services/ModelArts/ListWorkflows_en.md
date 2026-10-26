# ListWorkflows

The workflow list is displayed.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    Workflow description.
  --labels
    optional    string    query    Workflow labels.
  --limit
    optional    string    query    Limit for the maximum number of records that can be obtained at a time. For example, to obtain 20 to 29 records, set **offset** to **20** and **limit** to **10**.
  --name
    optional    string    query    Workflow name
  --offset
    optional    string    query    Offset for the maximum number of records that can be obtained at a time. For example, to obtain 20 to 29 records, set **offset** to **20** and **limit** to **10**.
  --search_type
    optional    string    query    Filtering mode. The options are as follows:
    - **equal**: exact match
    - **contain** fuzzy match
    
    The filtering fields are defined by each API. For example, if a workflow supports filtering by name, the filtering field is **name**. **name=workflow&search_type=contain** indicates that all workflows whose names contain **Workflow** are returned.
  --sort_by
    optional    string    query    Sorting field. For example, if **sort_by** is set to **create_time**, items are sorted by creation time.
  --status
    optional    string    query    Workflow status.
  --template_id
    optional    string    query    Workflow template ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListWorkflows --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListWorkflows --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "labels": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "search_type": "value",
    "sort_by": "value",
    "status": "value",
    "template_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListWorkflows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of workflows of the current user.
  count
    integer    Total number of workflows that meet the search criteria of the current user.
  items.[N].name
    string    Workflow name. The value is a string of 1 to 64 characters, which can contain only letters, digits, spaces, underscores (_), and hyphens (-). It must start with a letter.
  items.[N].workflow_id
    string    Workflow ID. The value is automatically generated in the background when a workflow is created.
  items.[N].created_at
    string    Workflow creation time.
  items.[N].description
    string    Workflow description.
  items.[N].steps.[N].name
    string    Workflow node name, which is unique in a DAG. The value is a string of 1 to 64 characters consisting of only letters, digits, spaces, underscores (_), and hyphens (-). It must start with a letter.
  items.[N].steps.[N].type
    string    Type of a node. The enumerated values are as follows:
    - Job training
    - Labeling
    - release_dataset Dataset Publishing
    - Releasing a Model
    - Service Deployment
    - mrs_job MRS Job
    - dataset_import: importing a dataset
    - create_dataset: creates a dataset.
  items.[N].steps.[N].inputs.[N].name
    string    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  items.[N].steps.[N].inputs.[N].type
    string    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  items.[N].steps.[N].inputs.[N].data
    object    Input data.
  items.[N].steps.[N].inputs.[N].value
    object    Input value.
  items.[N].steps.[N].outputs.[N].name
    string    Name of the output data.
  items.[N].steps.[N].outputs.[N].type
    string    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  items.[N].steps.[N].outputs.[N].config.{*}
    object    Output configuration.
  items.[N].steps.[N].created_at
    string    Time when the node is created.
  items.[N].steps.[N].title
    string    Workflow step title.
  items.[N].steps.[N].description
    string    Node description.
  items.[N].steps.[N].properties.{*}
    object    Step properties.
  items.[N].steps.[N].depend_steps.[N]
    array<string>    Front-end node on which the running depends.
  items.[N].steps.[N].conditions.[N].type
    string    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  items.[N].steps.[N].conditions.[N].left
    object    Branch when the node execution condition is true.
  items.[N].steps.[N].conditions.[N].right
    object    Branch when the node execution condition is false.
  items.[N].steps.[N].if_then_steps.[N]
    array<string>    One condition step branch.
  items.[N].steps.[N].else_then_steps.[N]
    array<string>    Another condition step branch.
  items.[N].steps.[N].policy.poll_interval_seconds
    string    Node execution interval.
  items.[N].steps.[N].policy.max_execution_minutes
    string    Maximum execution duration.
  items.[N].user_name
    string    Name of the user who creates the workflow.
  items.[N].workspace_id
    string    Workspace ID.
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
  items.[N].data.[N].name
    string    Name of the training data. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  items.[N].data.[N].type
    string    Type of the data source. The value can be dataset, obs, swr, model, label_task, service or image.
  items.[N].data.[N].value.{*}
    object    Data value.
  items.[N].data.[N].used_steps.[N]
    array<string>    Steps using the data.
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
  items.[N].source_workflow_id
    string    Copies data from a specified workflow. This parameter is mandatory when you create a workflow by copying it.
  items.[N].gallery_subscription.content_id
    string    Asset ID.
  items.[N].gallery_subscription.version_id
    string    Version ID.
  items.[N].gallery_subscription.expired_at
    string    Expiration time.
  items.[N].latest_execution.execution_id
    string    Workflow execution ID.
  items.[N].latest_execution.created_at
    string    Time when a workflow is created.
  items.[N].latest_execution.status
    string    Workflow status.
  items.[N].latest_execution.running_steps.[N]
    array<string>    Running steps.
  items.[N].latest_execution.current_steps.[N]
    array<string>    Current steps.
  items.[N].latest_execution.duration
    integer    Duration.
  items.[N].run_count
    integer    Number of times that a workflow has been executed.
  items.[N].param_ready
    boolean    Indicates whether all mandatory parameters of the current workflow are set.
  items.[N].source
    string    Workflow source. The value can be ai_gallery, indicating that the workflow is imported from the AI Gallery.
  items.[N].storages.[N].name
    string    Name of the workflow storage. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  items.[N].storages.[N].type
    string    Workflow storage type. Currently, only obs is supported.
  items.[N].storages.[N].path
    string    Root path of unified storage. Currently, only OBS paths are supported.
  items.[N].labels.[N]
    array<string>    Label set for the workflow.
  items.[N].assets.[N].name
    string    Asset name.
  items.[N].assets.[N].type
    string    Asset type. Enums:
    - **algorithm**: algorithm
    - **algorithm2**: new algorithm
    - **model**: model algorithm
  items.[N].assets.[N].content_id
    string    Asset ID, which can be obtained from the AI Gallery.
  items.[N].assets.[N].subscription_id
    string    Subscription ID, which can be obtained from the AI Gallery.
  items.[N].assets.[N].expired_at
    string    Expiration time.
  items.[N].sub_graphs.[N].name
    string    Subgraph name.
  items.[N].sub_graphs.[N].steps.[N]
    array<string>    Subgraph steps.
  items.[N].extend.{*}
    object    Extended field used by a billing workflow.
  items.[N].policy.use_scene
    string    Application scenario.
  items.[N].policy.scene_id
    string    Scenario ID.
  items.[N].policy.scenes.[N].id
    string    Scenario ID.
  items.[N].policy.scenes.[N].name
    string    Scenario name.
  items.[N].policy.scenes.[N].steps.[N]
    array<string>    Node list.
  items.[N].with_subscription
    boolean    Specifies whether to enable SMN message subscription. The default value is false, indicating that SMN message subscription is disabled.
  items.[N].smn_switch
    boolean    SMN status.
  items.[N].subscription_id
    string    SMN subscription ID.
  items.[N].exeml_template_id
    string    ExeML template ID.
  items.[N].last_modified_at
    string    Last modification time.
  items.[N].package.package_id
    string    UUID of the resource package.
  items.[N].package.status
    string    Resource package status.
  items.[N].package.pool_id
    string    Resource pool ID.
  items.[N].package.service_id
    string    Service ID.
  items.[N].package.workflow_id
    string    Workflow ID.
  items.[N].package.order.id
    string    Subscription ID.
  items.[N].package.order.sku.code
    string    Billing code.
  items.[N].package.order.sku.period
    string    Billing period.
  items.[N].package.order.sku.queries_limit
    integer    Number of queries.
  items.[N].package.order.sku.price
    number    Price.
  items.[N].package.order.sku_count
    string    Number of subscriptions.
  items.[N].package.consume_limit
    integer    Subscription restrictions.
  items.[N].package.current_consume
    integer    Current subscription.
  items.[N].package.current_date
    string    Current time.
  items.[N].package.limit_enable
    boolean    Restriction enabled.
  items.[N].package.created_at
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
    {
      "created_at": "2022-09-09T11:28:29.639658+08:00",
      "data": [
        {
          "name": "a2ff296da618452daa8243399f06db8e",
          "type": "obs",
          "used_steps": [
            "training_job1"
          ],
          "value": {
            "obs_url": "/test-lh/test-metrics/"
          }
        },
        {
          "name": "f78e46676a454ccdacb9907f589f8d67",
          "type": "obs",
          "used_steps": [
            "training_job2"
          ],
          "value": {
            "obs_url": "/test-lh/test-metrics/"
          }
        },
        {
          "name": "dee65054c96b4bf3b7ac98c0709f9ae0",
          "type": "obs",
          "used_steps": [
            "training_job3"
          ],
          "value": {
            "obs_url": "/test-lh/test-metrics/"
          }
        }
      ],
      "description": "",
      "labels": [
        "subgraph"
      ],
      "last_modified_at": "2022-10-28T16:49:13.056726+08:00",
      "latest_execution": {
        "created_at": "2022-10-28T16:49:03.894771+08:00",
        "duration": 209,
        "execution_id": "43e317e2-34b0-4348-9c1b-08d3083512e1",
        "status": "completed"
      },
      "name": "graph-test-has-condition-step",
      "param_ready": true,
      "parameters": [
        {
          "delay": true,
          "name": "is_true",
          "type": "bool",
          "used_steps": [
            "condition_step_test"
          ],
          "value": true
        },
        {
          "default": "modelarts.vm.cpu.8u",
          "description": "training specification",
          "format": "flavor",
          "name": "train_spec",
          "type": "str",
          "used_steps": [
            "training_job1",
            "training_job2",
            "training_job3"
          ]
        },
        {
          "default": "/test-lh/test-metrics/metrics.json",
          "name": "service_config1",
          "type": "str",
          "used_steps": [
            "training_job1"
          ]
        },
        {
          "default": "/test-lh/test-metrics/metrics.json",
          "name": "service_config2",
          "type": "str",
          "used_steps": [
            "training_job2"
          ]
        },
        {
          "default": "/test-lh/test-metrics/metrics.json",
          "name": "service_config3",
          "type": "str",
          "used_steps": [
            "training_job3"
          ]
        }
      ],
      "policy": {},
      "run_count": 2,
      "source_workflow_id": "05427e9d-42ac-4816-bd45-360c1bfd780b",
      "sub_graphs": [
        {
          "name": "stage_A",
          "steps": [
            "training_job1",
            "training_job2"
          ]
        }
      ],
      "user_name": "zuoping",
      "workflow_id": "6b596c75-fe1f-440b-be83-fe5e240133c4",
      "workspace_id": "0"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
