# ShowWorkflow

This API is used to query workflow details by ID.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/{{workflow_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts ShowWorkflow --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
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
  "steps": [
    {
      "conditions": [
        {
          "left": "$ref/parameters/is_true",
          "right": true,
          "type": "=="
        }
      ],
      "created_at": "2022-09-09T11:28:29.6438+08:00",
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
      "created_at": "2022-09-09T11:28:29.646244+08:00",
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
      "created_at": "2022-09-09T11:28:29.648868+08:00",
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
      "created_at": "2022-09-09T11:28:29.649982+08:00",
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
