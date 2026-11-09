# CreateWorkflow

Create a workflow. [For details about how to create a workflow, see [How to Develop a Workflow] (https://support.huaweicloud.com/workflow-modelarts/modelarts_workflow_0292.html).](tag:hc)

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Workflow name. The value is a string of 1 to 64 characters, which can contain only letters, digits, spaces, underscores (_), and hyphens (-). It must start with a letter.
  --assets.[N].content_id
    optional    string    body    Asset ID, which can be obtained from the AI Gallery.
  --assets.[N].expired_at
    optional    string    body    Expiration time.
  --assets.[N].name
    optional    string    body    Asset name.
  --assets.[N].subscription_id
    optional    string    body    Subscription ID, which can be obtained from the AI Gallery.
  --assets.[N].type
    optional    string    body    Asset type. Enums:
    - **algorithm**: algorithm
    - **algorithm2**: new algorithm
    - **model**: model algorithm
  --data.[N].name
    optional    string    body    Name of the training data. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --data.[N].type
    optional    string    body    Type of the data source. The value can be dataset, obs, swr, model, label_task, service or image.
  --data.[N].used_steps.[N]
    optional    array<string>    body    Steps using the data.
  --data.[N].value.{*}
    optional    object    body    Data value.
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
    optional    string    body    Workflow description.
  --exeml_template_id
    optional    string    body    ExeML template ID.
  --extend.{*}
    optional    object    body    Extended field used by a billing workflow.
  --gallery_subscription.content_id
    optional    string    body    Asset ID.
  --gallery_subscription.expired_at
    optional    string    body    Expiration time.
  --gallery_subscription.version_id
    optional    string    body    Version ID.
  --labels.[N]
    optional    array<string>    body    Label set for the workflow.
  --last_modified_at
    optional    string    body    Last modification time.
  --latest_execution.created_at
    optional    string    body    Time when a workflow is created.
  --latest_execution.current_steps.[N]
    optional    array<string>    body    Current steps.
  --latest_execution.duration
    optional    integer    body    Duration.
  --latest_execution.execution_id
    optional    string    body    Workflow execution ID.
  --latest_execution.running_steps.[N]
    optional    array<string>    body    Running steps.
  --latest_execution.status
    optional    string    body    Workflow status.
  --package.consume_limit
    optional    integer    body    Subscription restrictions.
  --package.created_at
    optional    string    body    Creation time.
  --package.current_consume
    optional    integer    body    Current subscription.
  --package.current_date
    optional    string    body    Current time.
  --package.limit_enable
    optional    boolean    body    Restriction enabled.
  --package.order.id
    optional    string    body    Subscription ID.
  --package.order.sku.code
    optional    string    body    Billing code.
  --package.order.sku.period
    optional    string    body    Billing period.
  --package.order.sku.price
    optional    number    body    Price.
  --package.order.sku.queries_limit
    optional    integer    body    Number of queries.
  --package.order.sku_count
    optional    string    body    Number of subscriptions.
  --package.package_id
    optional    string    body    UUID of the resource package.
  --package.pool_id
    optional    string    body    Resource pool ID.
  --package.service_id
    optional    string    body    Service ID.
  --package.status
    optional    string    body    Resource package status.
  --package.workflow_id
    optional    string    body    Workflow ID.
  --param_ready
    optional    boolean    body    Indicates whether all mandatory parameters of the current workflow are set.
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
  --policy.scene_id
    optional    string    body    Scenario ID.
  --policy.scenes.[N].id
    optional    string    body    Scenario ID.
  --policy.scenes.[N].name
    optional    string    body    Scenario name.
  --policy.scenes.[N].steps.[N]
    optional    array<string>    body    Node list.
  --policy.use_scene
    optional    string    body    Application scenario.
  --run_count
    optional    integer    body    Number of times that a workflow has been executed.
  --smn_switch
    optional    boolean    body    SMN status.
  --source
    optional    string    body    Workflow source. The value can be ai_gallery, indicating that the workflow is imported from the AI Gallery.
  --source_workflow_id
    optional    string    body    Copies data from a specified workflow. This parameter is mandatory when you create a workflow by copying it.
  --steps.[N].conditions.[N].left
    optional    object    body    Branch when the node execution condition is true.
  --steps.[N].conditions.[N].right
    optional    object    body    Branch when the node execution condition is false.
  --steps.[N].conditions.[N].type
    optional    string    body    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  --steps.[N].created_at
    optional    string    body    Time when the node is created.
  --steps.[N].depend_steps.[N]
    optional    array<string>    body    Front-end node on which the running depends.
  --steps.[N].description
    optional    string    body    Node description.
  --steps.[N].else_then_steps.[N]
    optional    array<string>    body    Another condition step branch.
  --steps.[N].if_then_steps.[N]
    optional    array<string>    body    One condition step branch.
  --steps.[N].inputs.[N].data
    optional    object    body    Input data.
  --steps.[N].inputs.[N].name
    optional    string    body    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  --steps.[N].inputs.[N].type
    optional    string    body    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  --steps.[N].inputs.[N].value
    optional    object    body    Input value.
  --steps.[N].name
    optional    string    body    Workflow node name, which is unique in a DAG. The value is a string of 1 to 64 characters consisting of only letters, digits, spaces, underscores (_), and hyphens (-). It must start with a letter.
  --steps.[N].outputs.[N].config.{*}
    optional    object    body    Output configuration.
  --steps.[N].outputs.[N].name
    optional    string    body    Name of the output data.
  --steps.[N].outputs.[N].type
    optional    string    body    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  --steps.[N].policy.max_execution_minutes
    optional    string    body    Maximum execution duration.
  --steps.[N].policy.poll_interval_seconds
    optional    string    body    Node execution interval.
  --steps.[N].properties.{*}
    optional    object    body    Step properties.
  --steps.[N].title
    optional    string    body    Workflow step title.
  --steps.[N].type
    optional    string    body    Type of a node. The enumerated values are as follows:
    - Job training
    - Labeling
    - release_dataset Dataset Publishing
    - Releasing a Model
    - Service Deployment
    - mrs_job MRS Job
    - dataset_import: importing a dataset
    - create_dataset: creates a dataset.
  --storages.[N].name
    optional    string    body    Name of the workflow storage. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --storages.[N].path
    optional    string    body    Root path of unified storage. Currently, only OBS paths are supported.
  --storages.[N].type
    optional    string    body    Workflow storage type. Currently, only obs is supported.
  --sub_graphs.[N].name
    optional    string    body    Subgraph name.
  --sub_graphs.[N].steps.[N]
    optional    array<string>    body    Subgraph steps.
  --subscription_id
    optional    string    body    SMN subscription ID.
  --user_name
    optional    string    body    Name of the user who creates the workflow.
  --with_subscription
    optional    boolean    body    Specifies whether to enable SMN message subscription. The default value is false, indicating that SMN message subscription is disabled.
  --workspace_id
    optional    string    body    Workspace ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateWorkflow --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflow --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assets": [
      {
        "content_id": "string",
        "expired_at": "string",
        "name": "string",
        "subscription_id": "string",
        "type": "string"
      }
    ],
    "data": [
      {
        "name": "training_set",
        "type": "dataset",
        "used_steps": [
          {}
        ],
        "value": {
          "{*}": "value"
        }
      }
    ],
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
    "description": "this is a demo workflow",
    "exeml_template_id": "string",
    "extend": {
      "{*}": "value"
    },
    "gallery_subscription": {
      "content_id": "string",
      "expired_at": "string",
      "version_id": "string"
    },
    "labels": [
      {}
    ],
    "last_modified_at": "string",
    "latest_execution": {
      "created_at": "string",
      "current_steps": [
        {}
      ],
      "duration": 0,
      "execution_id": "string",
      "running_steps": [
        {}
      ],
      "status": "string"
    },
    "name": "MyWorkflow",
    "package": {
      "consume_limit": 0,
      "created_at": "string",
      "current_consume": 0,
      "current_date": "string",
      "limit_enable": true,
      "order": {
        "id": "string",
        "sku": {
          "code": "string",
          "period": "string",
          "price": 0,
          "queries_limit": 0
        },
        "sku_count": "string"
      },
      "package_id": "string",
      "pool_id": "string",
      "service_id": "string",
      "status": "string",
      "workflow_id": "string"
    },
    "param_ready": true,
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
    "policy": {
      "scene_id": "string",
      "scenes": [
        {
          "id": "string",
          "name": "string",
          "steps": [
            {}
          ]
        }
      ],
      "use_scene": "string"
    },
    "run_count": 0,
    "smn_switch": true,
    "source": "string",
    "source_workflow_id": "0cc9e131-86e7-445b-8134-0cdb74b431e1",
    "steps": [
      {
        "conditions": [
          {
            "left": {},
            "right": {},
            "type": "string"
          }
        ],
        "created_at": "string",
        "depend_steps": [
          {}
        ],
        "description": "string",
        "else_then_steps": [
          {}
        ],
        "if_then_steps": [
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
        "name": "MyStep",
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
          "max_execution_minutes": "string",
          "poll_interval_seconds": "string"
        },
        "properties": {
          "{*}": "value"
        },
        "title": "string",
        "type": "job"
      }
    ],
    "storages": [
      {
        "name": "storage_test",
        "path": "test-storage/train",
        "type": "obs"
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
    "subscription_id": "string",
    "user_name": "ei_modelarts_z00424192_01",
    "with_subscription": true,
    "workspace_id": "7e051a7091194862a4009cc81423de8b"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  name
    string    Workflow name. The value is a string of 1 to 64 characters, which can contain only letters, digits, spaces, underscores (_), and hyphens (-). It must start with a letter.
  workflow_id
    string    Workflow ID. The value is automatically generated in the background when a workflow is created.
  created_at
    string    Workflow creation time.
  description
    string    Workflow description.
  steps.[N].name
    string    Workflow node name, which is unique in a DAG. The value is a string of 1 to 64 characters consisting of only letters, digits, spaces, underscores (_), and hyphens (-). It must start with a letter.
  steps.[N].type
    string    Type of a node. The enumerated values are as follows:
    - Job training
    - Labeling
    - release_dataset Dataset Publishing
    - Releasing a Model
    - Service Deployment
    - mrs_job MRS Job
    - dataset_import: importing a dataset
    - create_dataset: creates a dataset.
  steps.[N].inputs.[N].name
    string    Name of the input data. The value can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  steps.[N].inputs.[N].type
    string    Input item type. Options:
    - dataset: dataset
    - obs: OBS
    - data_selector: data selection
  steps.[N].inputs.[N].data
    object    Input data.
  steps.[N].inputs.[N].value
    object    Input value.
  steps.[N].outputs.[N].name
    string    Name of the output data.
  steps.[N].outputs.[N].type
    string    Output item type. Options:
    - obs: OBS
    - model: AI application metamodel
  steps.[N].outputs.[N].config.{*}
    object    Output configuration.
  steps.[N].created_at
    string    Time when the node is created.
  steps.[N].title
    string    Workflow step title.
  steps.[N].description
    string    Node description.
  steps.[N].properties.{*}
    object    Step properties.
  steps.[N].depend_steps.[N]
    array<string>    Front-end node on which the running depends.
  steps.[N].conditions.[N].type
    string    Judgment type, for example, == (equal to) or! = (not equal to), > (greater than), >= (greater than or equal to), < (less than), <= (less than or equal to), in (included), or (or).
  steps.[N].conditions.[N].left
    object    Branch when the node execution condition is true.
  steps.[N].conditions.[N].right
    object    Branch when the node execution condition is false.
  steps.[N].if_then_steps.[N]
    array<string>    One condition step branch.
  steps.[N].else_then_steps.[N]
    array<string>    Another condition step branch.
  steps.[N].policy.poll_interval_seconds
    string    Node execution interval.
  steps.[N].policy.max_execution_minutes
    string    Maximum execution duration.
  user_name
    string    Name of the user who creates the workflow.
  workspace_id
    string    Workspace ID.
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
  data.[N].name
    string    Name of the training data. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  data.[N].type
    string    Type of the data source. The value can be dataset, obs, swr, model, label_task, service or image.
  data.[N].value.{*}
    object    Data value.
  data.[N].used_steps.[N]
    array<string>    Steps using the data.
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
  source_workflow_id
    string    Copies data from a specified workflow. This parameter is mandatory when you create a workflow by copying it.
  gallery_subscription.content_id
    string    Asset ID.
  gallery_subscription.version_id
    string    Version ID.
  gallery_subscription.expired_at
    string    Expiration time.
  latest_execution.execution_id
    string    Workflow execution ID.
  latest_execution.created_at
    string    Time when a workflow is created.
  latest_execution.status
    string    Workflow status.
  latest_execution.running_steps.[N]
    array<string>    Running steps.
  latest_execution.current_steps.[N]
    array<string>    Current steps.
  latest_execution.duration
    integer    Duration.
  run_count
    integer    Number of times that a workflow has been executed.
  param_ready
    boolean    Indicates whether all mandatory parameters of the current workflow are set.
  source
    string    Workflow source. The value can be ai_gallery, indicating that the workflow is imported from the AI Gallery.
  storages.[N].name
    string    Name of the workflow storage. The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  storages.[N].type
    string    Workflow storage type. Currently, only obs is supported.
  storages.[N].path
    string    Root path of unified storage. Currently, only OBS paths are supported.
  labels.[N]
    array<string>    Label set for the workflow.
  assets.[N].name
    string    Asset name.
  assets.[N].type
    string    Asset type. Enums:
    - **algorithm**: algorithm
    - **algorithm2**: new algorithm
    - **model**: model algorithm
  assets.[N].content_id
    string    Asset ID, which can be obtained from the AI Gallery.
  assets.[N].subscription_id
    string    Subscription ID, which can be obtained from the AI Gallery.
  assets.[N].expired_at
    string    Expiration time.
  sub_graphs.[N].name
    string    Subgraph name.
  sub_graphs.[N].steps.[N]
    array<string>    Subgraph steps.
  extend.{*}
    object    Extended field used by a billing workflow.
  policy.use_scene
    string    Application scenario.
  policy.scene_id
    string    Scenario ID.
  policy.scenes.[N].id
    string    Scenario ID.
  policy.scenes.[N].name
    string    Scenario name.
  policy.scenes.[N].steps.[N]
    array<string>    Node list.
  with_subscription
    boolean    Specifies whether to enable SMN message subscription. The default value is false, indicating that SMN message subscription is disabled.
  smn_switch
    boolean    SMN status.
  subscription_id
    string    SMN subscription ID.
  exeml_template_id
    string    ExeML template ID.
  last_modified_at
    string    Last modification time.
  package.package_id
    string    UUID of the resource package.
  package.status
    string    Resource package status.
  package.pool_id
    string    Resource pool ID.
  package.service_id
    string    Service ID.
  package.workflow_id
    string    Workflow ID.
  package.order.id
    string    Subscription ID.
  package.order.sku.code
    string    Billing code.
  package.order.sku.period
    string    Billing period.
  package.order.sku.queries_limit
    integer    Number of queries.
  package.order.sku.price
    number    Price.
  package.order.sku_count
    string    Number of subscriptions.
  package.consume_limit
    integer    Subscription restrictions.
  package.current_consume
    integer    Current subscription.
  package.current_date
    string    Current time.
  package.limit_enable
    boolean    Restriction enabled.
  package.created_at
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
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
  "name": "graph-test-has-condition-step",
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
      "description": "training specificaiton",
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
  "steps": [
    {
      "conditions": [
        {
          "left": "$ref/parameters/is_true",
          "right": true,
          "type": "=="
        }
      ],
      "description": "",
      "else_then_steps": [
        "training_job2"
      ],
      "if_then_steps": [
        "training_job1"
      ],
      "name": "condition_step_test",
      "policy": {},
      "title": "condition_step_test",
      "type": "condition"
    },
    {
      "depend_steps": [
        "condition_step_test"
      ],
      "description": "",
      "inputs": [
        {
          "data": "$ref/data/a2ff296da618452daa8243399f06db8e",
          "name": "data_url",
          "type": "obs"
        }
      ],
      "name": "training_job1",
      "outputs": [
        {
          "config": {
            "obs_url": "/test-lh/test-metrics/"
          },
          "name": "train_url",
          "type": "obs"
        },
        {
          "config": {
            "config_file": "$ref/parameters/service_config1"
          },
          "name": "service-link",
          "type": "service_content"
        }
      ],
      "policy": {},
      "properties": {
        "algorithm": {
          "id": "21ef85a8-5e40-4618-95ee-aa48ec224b43",
          "parameters": []
        },
        "kind": "job",
        "metadata": {
          "name": "workflow-b0b9fa4c06254b2ebb0e48ba1f7a916c"
        },
        "spec": {
          "resource": {
            "flavor_id": "$ref/parameters/train_spec",
            "node_count": 1,
            "policy": "regular"
          }
        }
      },
      "title": "labeling",
      "type": "job"
    },
    {
      "depend_steps": [
        "condition_step_test"
      ],
      "description": "",
      "inputs": [
        {
          "data": "$ref/data/f78e46676a454ccdacb9907f589f8d67",
          "name": "data_url",
          "type": "obs"
        }
      ],
      "name": "training_job2",
      "outputs": [
        {
          "config": {
            "obs_url": "/test-lh/test-metrics/"
          },
          "name": "train_url",
          "type": "obs"
        },
        {
          "config": {
            "config_file": "$ref/parameters/service_config2"
          },
          "name": "service-link",
          "type": "service_content"
        }
      ],
      "policy": {},
      "properties": {
        "algorithm": {
          "id": "21ef85a8-5e40-4618-95ee-aa48ec224b43",
          "parameters": []
        },
        "kind": "job",
        "metadata": {
          "name": "workflow-4a4317eb49ad4370bd087e6b726d84cf"
        },
        "spec": {
          "resource": {
            "flavor_id": "$ref/parameters/train_spec",
            "node_count": 1,
            "policy": "regular"
          }
        }
      },
      "title": "labeling",
      "type": "job"
    },
    {
      "depend_steps": [
        "training_job1",
        "training_job2"
      ],
      "description": "",
      "inputs": [
        {
          "data": "$ref/data/dee65054c96b4bf3b7ac98c0709f9ae0",
          "name": "data_url",
          "type": "obs"
        }
      ],
      "name": "training_job3",
      "outputs": [
        {
          "config": {
            "obs_url": "/test-lh/test-metrics/"
          },
          "name": "train_url",
          "type": "obs"
        },
        {
          "config": {
            "config_file": "$ref/parameters/service_config3"
          },
          "name": "service-link",
          "type": "service_content"
        }
      ],
      "policy": {},
      "properties": {
        "algorithm": {
          "id": "21ef85a8-5e40-4618-95ee-aa48ec224b43",
          "parameters": []
        },
        "kind": "job",
        "metadata": {
          "name": "workflow-3039303b3ae14f3e9eed416ba6361b1f"
        },
        "spec": {
          "resource": {
            "flavor_id": "$ref/parameters/train_spec",
            "node_count": 1,
            "policy": "regular"
          }
        }
      },
      "title": "labeling",
      "type": "job"
    }
  ],
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
