# ShowWorkflow

通过ID查询Workflow工作流详情。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/{{workflow_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    工作流的ID。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

```bash
hcloud ModelArts ShowWorkflow --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    Workflow工作流名称，1到64位只包含中英文、数字、空格、下划线（_）和中划线（-），并且以中英文开头。
  workflow_id
    string    Workflow工作流ID。创建工作流时后台自动生成。
  created_at
    string    Workflow工作流的创建时间。
  description
    string    Workflow工作流的描述信息。
  steps.[N].name
    string    Workflow工作流节点的名称，在一个DAG中唯一，1到64位只包含中英文，数字，空格，下划线（_）和中划线（-），并且以中英文开头。
  steps.[N].type
    string    节点的类型，枚举值如下:
    - job 训练
    - labeling 标注
    - release_dataset 数据集发布
    - model 模型发布
    - service 服务部署
    - mrs_job MRS作业
    - dataset_import 数据集导入
    - create_dataset 创建数据集
  steps.[N].inputs.[N].name
    string    输入数据的名称，支持1到64位只包含英文、数字、下划线（_）和中划线（-）的字符。
  steps.[N].inputs.[N].type
    string    输入项类型。枚举值如下：
    - dataset：数据集
    - obs：OBS
    - data_selector：数据选择
  steps.[N].inputs.[N].data
    object    输入项数据。
  steps.[N].inputs.[N].value
    object    输入项的值。
  steps.[N].outputs.[N].name
    string    输出数据的名称。
  steps.[N].outputs.[N].type
    string    输出项类型。枚举值如下：
    - obs：OBS
    - model：AI应用元模型
  steps.[N].outputs.[N].config.{*}
    object    输出配置。
  steps.[N].created_at
    string    节点的创建时间。
  steps.[N].title
    string    工作流节点标题。
  steps.[N].description
    string    节点的描述信息。
  steps.[N].properties.{*}
    object    节点属性。
  steps.[N].depend_steps.[N]
    array<string>    运行依赖的前置节点。
  steps.[N].conditions.[N].type
    string    判断类型，例如==（等于）、!=（不等于）、>（大于）、>=（大于等于）、<（小于）、<=（小于等于）、in（包含）、or（或）。
  steps.[N].conditions.[N].left
    object    节点执行条件为true时的分支。
  steps.[N].conditions.[N].right
    object    节点执行条件为false时的分支。
  steps.[N].if_then_steps.[N]
    array<string>    条件节点分支。
  steps.[N].else_then_steps.[N]
    array<string>    条件节点另一分支。
  steps.[N].policy.poll_interval_seconds
    string    节点执行间隔。
  steps.[N].policy.max_execution_minutes
    string    最大执行时间。
  user_name
    string    创建Workflow工作流的用户名。
  workspace_id
    string    工作空间ID。
  data_requirements.[N].name
    string    训练数据的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  data_requirements.[N].type
    string    数据来源类型。枚举值如下：
    - dataset：数据集
    - obs：OBS
    - swr：SWR
    - model_list：AI应用列表
    - label_task：标注任务
    - service：在线服务
  data_requirements.[N].conditions.[N].attribute
    string    条件属性，参数的某个字段值。
  data_requirements.[N].conditions.[N].operator
    string    操作，当前只支持equal操作。
  data_requirements.[N].conditions.[N].value
    object    取值。
  data_requirements.[N].value.{*}
    object    数据的值。
  data_requirements.[N].used_steps.[N]
    array<string>    使用了这条数据的工作流节点。
  data_requirements.[N].delay
    boolean    延时参数标记。
  data.[N].name
    string    训练数据的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  data.[N].type
    string    数据来源的类型，可选值为dataset、obs、swr、model、label_task、service、image。
  data.[N].value.{*}
    object    数据的值。
  data.[N].used_steps.[N]
    array<string>    使用数据的节点。
  parameters.[N].name
    string    Workflow工作流配置参数的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  parameters.[N].type
    string    参数的类型，枚举值如下:
    - str：字符串
    - int：整型
    - bool：布尔类型
    - float：浮点型
  parameters.[N].description
    string    Workflow工作流配置参数的描述。
  parameters.[N].example
    object    Workflow工作流配置参数的样例。
  parameters.[N].delay
    boolean    是否为延迟输入的参数，默认为否。
  parameters.[N].default
    object    配置参数的默认值。
  parameters.[N].value
    object    参数值。
  parameters.[N].enum.[N]
    array<string>    Workflow工作流配置参数的枚举项。
  parameters.[N].used_steps.[N]
    array<string>    使用这个参数的工作流节点。
  parameters.[N].format
    string    数据格式。
  parameters.[N].constraint.{*}
    object    限制条件。
  source_workflow_id
    string    从指定Workflow工作流进行复制。通过复制来创建Workflow时必填。
  gallery_subscription.content_id
    string    资产ID。
  gallery_subscription.version_id
    string    版本ID。
  gallery_subscription.expired_at
    string    超期时间。
  latest_execution.execution_id
    string    工作流执行ID。
  latest_execution.created_at
    string    工作流执行的创建时间。
  latest_execution.status
    string    工作流状态。
  latest_execution.running_steps.[N]
    array<string>    运行的节点。
  latest_execution.current_steps.[N]
    array<string>    当前节点。
  latest_execution.duration
    integer    运行时长。
  run_count
    integer    工作流的已运行次数。
  param_ready
    boolean    当前工作流的必选参数是否都已填完。
  source
    string    工作流来源，可选值为ai_gallery，表示工作流是从AI Gallery导入的。
  storages.[N].name
    string    工作流存储的名称。填写1-64位，只包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  storages.[N].type
    string    工作流存储的类型，当前只支持obs。
  storages.[N].path
    string    统一存储的根路径，当前只支持OBS路径。
  labels.[N]
    array<string>    为Workflow工作流设置的标签。
  assets.[N].name
    string    资产名称。
  assets.[N].type
    string    资产类型，枚举如下:
    - algorithm：算法
    - algorithm2：新算法
    - model：模型算法
  assets.[N].content_id
    string    资产ID，可在AI Gallery中获取。
  assets.[N].subscription_id
    string    订阅ID，可在AI Gallery中获取。
  assets.[N].expired_at
    string    超期时间。
  sub_graphs.[N].name
    string    子图名称。
  sub_graphs.[N].steps.[N]
    array<string>    子图step成员。
  extend.{*}
    object    计费工作流使用的拓展字段。
  policy.use_scene
    string    使用场景。
  policy.scene_id
    string    场景ID。
  policy.scenes.[N].id
    string    场景ID。
  policy.scenes.[N].name
    string    场景名称。
  policy.scenes.[N].steps.[N]
    array<string>    节点列表。
  with_subscription
    boolean    工作流SMN消息订阅开关，默认为false，表示关闭消息订阅开关。
  smn_switch
    boolean    SMN开关。
  subscription_id
    string    SMN消息订阅ID。
  exeml_template_id
    string    自动学习模板ID。
  last_modified_at
    string    最近一次修改的时间。
  package.package_id
    string    资源包的UUID。
  package.status
    string    资源包状态。
  package.pool_id
    string    资源池ID。
  package.service_id
    string    服务ID。
  package.workflow_id
    string    Workflow工作流ID。
  package.order.id
    string    订阅ID。
  package.order.sku.code
    string    计费码。
  package.order.sku.period
    string    计费时期。
  package.order.sku.queries_limit
    integer    查询次数。
  package.order.sku.price
    number    价格。
  package.order.sku_count
    string    订阅计数。
  package.consume_limit
    integer    订阅限制。
  package.current_consume
    integer    当前订阅。
  package.current_date
    string    当前时间。
  package.limit_enable
    boolean    限制标记。
  package.created_at
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
