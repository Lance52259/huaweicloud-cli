# UpdateWorkflowExecution

通过ID更新Workflow Exectuion。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/workflows/{{workflow_id}}/executions/{{execution_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    string    path    工作流执行ID。
  --workflow_id
    required    string    path    工作流的ID。
  --created_at
    optional    string    body    创建时间。
  --data_requirements.[N].conditions.[N].attribute
    optional    string    body    条件属性，参数的某个字段值。
  --data_requirements.[N].conditions.[N].operator
    optional    string    body    操作，当前只支持equal操作。
  --data_requirements.[N].conditions.[N].value
    optional    object    body    取值。
  --data_requirements.[N].delay
    optional    boolean    body    延时参数标记。
  --data_requirements.[N].name
    optional    string    body    训练数据的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  --data_requirements.[N].type
    optional    string    body    数据来源类型。枚举值如下：
    - dataset：数据集
    - obs：OBS
    - swr：SWR
    - model_list：AI应用列表
    - label_task：标注任务
    - service：在线服务
  --data_requirements.[N].used_steps.[N]
    optional    array<string>    body    使用了这条数据的工作流节点。
  --data_requirements.[N].value.{*}
    optional    object    body    数据的值。
  --description
    optional    string    body    执行记录描述。
  --duration
    optional    string    body    执行的时长。
  --events.[N]
    optional    array<string>    body    执行的事件。
  --execution_id
    optional    string    body    工作流执行ID。
  --labels.[N]
    optional    array<string>    body    为执行记录设置的标签。
  --name
    optional    string    body    执行记录名称。
  --parameters.[N].constraint.{*}
    optional    object    body    限制条件。
  --parameters.[N].default
    optional    object    body    配置参数的默认值。
  --parameters.[N].delay
    optional    boolean    body    是否为延迟输入的参数，默认为否。
  --parameters.[N].description
    optional    string    body    Workflow工作流配置参数的描述。
  --parameters.[N].enum.[N]
    optional    array<string>    body    Workflow工作流配置参数的枚举项。
  --parameters.[N].example
    optional    object    body    Workflow工作流配置参数的样例。
  --parameters.[N].format
    optional    string    body    数据格式。
  --parameters.[N].name
    optional    string    body    Workflow工作流配置参数的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  --parameters.[N].type
    optional    string    body    参数的类型，枚举值如下:
    - str：字符串
    - int：整型
    - bool：布尔类型
    - float：浮点型
  --parameters.[N].used_steps.[N]
    optional    array<string>    body    使用这个参数的工作流节点。
  --parameters.[N].value
    optional    object    body    参数值。
  --policies.use_cache
    optional    boolean    body    是否使用缓存。
  --scene_id
    optional    string    body    自定义场景ID。
  --scene_name
    optional    string    body    自定义场景名称。
  --status
    optional    string    body    执行记录状态。
  --steps_execution.[N].conditions.[N].left
    optional    object    body    节点执行条件为true时的分支。
  --steps_execution.[N].conditions.[N].right
    optional    object    body    节点执行条件为false时的分支。
  --steps_execution.[N].conditions.[N].type
    optional    string    body    判断类型，例如==（等于）、!=（不等于）、>（大于）、>=（大于等于）、<（小于）、<=（小于等于）、in（包含）、or（或）。
  --steps_execution.[N].conditions_execution.metric_list.[N].key
    optional    string    body    度量信息metric的key。
  --steps_execution.[N].conditions_execution.metric_list.[N].value
    optional    object    body    度量信息metric的值。
  --steps_execution.[N].conditions_execution.result
    optional    string    body    执行结果。
  --steps_execution.[N].duration
    optional    integer    body    Execution执行的运行时长。
  --steps_execution.[N].error_info.error_code
    optional    string    body    错误码。
  --steps_execution.[N].error_info.error_message
    optional    string    body    错误信息。
  --steps_execution.[N].events.[N]
    optional    array<string>    body    节点发生的事件。
  --steps_execution.[N].inputs.[N].data
    optional    object    body    输入项数据。
  --steps_execution.[N].inputs.[N].name
    optional    string    body    输入数据的名称，支持1到64位只包含英文、数字、下划线（_）和中划线（-）的字符。
  --steps_execution.[N].inputs.[N].type
    optional    string    body    输入项类型。枚举值如下：
    - dataset：数据集
    - obs：OBS
    - data_selector：数据选择
  --steps_execution.[N].inputs.[N].value
    optional    object    body    输入项的值。
  --steps_execution.[N].instance_id
    optional    string    body    实例ID。
  --steps_execution.[N].outputs.[N].config.{*}
    optional    object    body    输出配置。
  --steps_execution.[N].outputs.[N].name
    optional    string    body    输出数据的名称。
  --steps_execution.[N].outputs.[N].type
    optional    string    body    输出项类型。枚举值如下：
    - obs：OBS
    - model：AI应用元模型
  --steps_execution.[N].policy.execution_policy
    optional    string    body    执行策略，可选值如下：
    - retry：重试
    - stop：停止
    - continue：继续运行
  --steps_execution.[N].policy.use_cache
    optional    boolean    body    是否使用的是缓存。
  --steps_execution.[N].properties.{*}
    optional    object    body    节点的属性。
  --steps_execution.[N].status
    optional    string    body    节点的状态。枚举值如下：
    - init：初始化
    - wait_inputs：等待输入
    - pending：等待
    - creating：创建中
    - created：创建成功
    - create_failed：创建失败
    - running：运行中
    - stopping：停止中
    - stopped：停止
    - timeout：超时
    - completed：完成
    - failed：失败
    - hold：持有
    - skipped：跳过
  --steps_execution.[N].step_name
    optional    string    body    节点的名称，在一个DAG中唯一，1到64位只包含中英文，数字，空格，下划线（_）和中划线（-），并且以中英文开头。
  --steps_execution.[N].step_title
    optional    string    body    节点标题。
  --steps_execution.[N].step_uuid
    optional    string    body    节点的UUID，唯一性标识。
  --steps_execution.[N].type
    optional    string    body    节点的类型。
  --sub_graphs.[N].name
    optional    string    body    子图名称。
  --sub_graphs.[N].steps.[N]
    optional    array<string>    body    子图step成员。
  --workflow_id
    optional    string    body    Workflow工作流ID。
  --workflow_name
    optional    string    body    工作流名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  --workspace_id
    optional    string    body    工作空间ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts UpdateWorkflowExecution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts UpdateWorkflowExecution --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
        "description": "该参数为一个算法的ID",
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
            "type": "dataset：数据集。",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts UpdateWorkflowExecution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_at
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
  name
    string    **参数解释**：执行记录名称。
    **取值范围**：不涉及。
  execution_id
    string    **参数解释**：工作流执行ID。[获取方法请参见[获取Execution列表](ListWorkflowExecutions.xml)。](tag:hc)。
    **取值范围**：不涉及。
  description
    string    **参数解释**：执行记录描述。
    **取值范围**：不涉及。
  status
    string    **参数解释**：执行记录状态。
    **取值范围**：枚举值如下：
    - init：初始化
    - running：运行中
    - completed：运行成功
    - stopped：已停止
    - abnormal：异常
  workspace_id
    string    **参数解释**：工作空间ID。获取方法请参见[查询工作空间列表](ListWorkspace.xml)。
    **取值范围**：不涉及。
  workflow_id
    string    **参数解释**：Workflow工作流ID。
    **取值范围**：不涉及。
  workflow_name
    string    **参数解释**：工作流名称。
    **取值范围**：不涉及。
  scene_id
    string    **参数解释**：自定义场景ID，[获取方法请参见[查询工作流执行记录列表](CreateWorkflow.xml)](tag:hc)。
    **取值范围**：不涉及。
  scene_name
    string    **参数解释**：自定义场景名称。
    **取值范围**：不涉及。
  steps_execution.[N].step_name
    string    **参数解释**：节点的名称，在一个DAG中唯一。
    **取值范围**：不涉及。
  steps_execution.[N].execution_name
    string    **参数解释**：执行记录的名称。
    **取值范围**：不涉及。
  steps_execution.[N].name
    string    **参数解释**：执行记录与节点的组合名称。
    **取值范围**：不涉及。
  steps_execution.[N].uuid
    string    **参数解释**：唯一标识uuid。创建节点执行时，后台自动生成。
    **取值范围**：不涉及。
  steps_execution.[N].execution_uuid
    string    **参数解释**：执行记录的UUID。
    **取值范围**：不涉及。
  steps_execution.[N].created_at
    string    **参数解释**：Execution执行的创建时间。
    **取值范围**：不涉及。
  steps_execution.[N].updated_at
    string    **参数解释**：Execution执行的更新时间。
    **取值范围**：不涉及。
  steps_execution.[N].duration
    integer    **参数解释**：Execution执行的运行时长。
    **取值范围**：不涉及。
  steps_execution.[N].type
    string    **参数解释**：节点的类型。
    **取值范围**：枚举值如下:
    - job：训练
    - labeling：标注
    - release_dataset：数据集发布
    - model：模型发布
    - service：服务部署
    - mrs_job：MRS作业
    - dataset_import：数据集导入
    - create_dataset：创建数据集
  steps_execution.[N].instance_id
    string    **参数解释**：实例ID。
    **取值范围**：不涉及。
  steps_execution.[N].status
    string    **参数解释**：节点的状态。
    **取值范围**：枚举值如下：
    - init：初始化
    - wait_inputs：等待输入
    - pending：等待
    - creating：创建中
    - created：创建成功
    - create_failed：创建失败
    - running：运行中
    - stopping：停止中
    - stopped：停止
    - timeout：超时
    - completed：完成
    - failed：失败
    - hold：暂停
    - skipped：跳过
  steps_execution.[N].inputs.[N].name
    string    **参数解释**：输入数据的名称。
    **取值范围**：不涉及。
  steps_execution.[N].inputs.[N].type
    string    **参数解释**：输入项类型。
    **取值范围**：枚举值如下：
    - dataset：数据集
    - obs：OBS
    - data_selector：数据选择
  steps_execution.[N].inputs.[N].data
    object    **参数解释**：输入项数据。
  steps_execution.[N].inputs.[N].value
    object    **参数解释**：输入项的值。
  steps_execution.[N].outputs.[N].name
    string    **参数解释**：输出数据的名称。
    **取值范围**：不涉及。
  steps_execution.[N].outputs.[N].type
    string    **参数解释**：输出项类型。
    **取值范围**：枚举值如下：
    - obs：OBS
    - model：AI应用元模型
  steps_execution.[N].outputs.[N].config.{*}
    object    **参数解释**：输出配置。
  steps_execution.[N].step_uuid
    string    **参数解释**：节点的UUID，唯一性标识。
    **取值范围**：不涉及。
  steps_execution.[N].properties.{*}
    string    **参数解释**：节点的属性。
  steps_execution.[N].events.[N]
    array<string>    **参数解释**：节点发生的事件。
  steps_execution.[N].error_info.error_code
    string    **参数解释**：错误码。
    **取值范围**：不涉及。
  steps_execution.[N].error_info.error_message
    string    **参数解释**：错误信息。
    **取值范围**：不涉及。
  steps_execution.[N].policy.execution_policy
    string    **参数解释**：执行策略，
    **取值范围**：可选值如下：
    - retry：重试
    - stop：停止
    - continue：继续运行
  steps_execution.[N].policy.use_cache
    boolean    **参数解释**：是否使用的是缓存。
    **取值范围**：
    - true：是缓存
    - false：不是缓存
  steps_execution.[N].conditions_execution.result
    string    **参数解释**：执行结果。
    **取值范围**：不涉及。
  steps_execution.[N].conditions_execution.metric_list.[N].key
    string    度量信息metric的key。
  steps_execution.[N].conditions_execution.metric_list.[N].value
    object    度量信息metric的值。
  steps_execution.[N].step_title
    string    **参数解释**：节点标题。
    **取值范围**：不涉及。
  steps_execution.[N].conditions.[N].type
    string    **参数解释**：判断类型，例如==（等于）、!=（不等于）、>（大于）、>=（大于等于）、<（小于）、<=（小于等于）、in（包含）、or（或）。
    **取值范围**：不涉及。
  steps_execution.[N].conditions.[N].left
    object    **参数解释**：节点执行条件为true时的分支。
  steps_execution.[N].conditions.[N].right
    object    **参数解释**：节点执行条件为false时的分支。
  sub_graphs.[N].name
    string    **参数解释**：子图名称。
    **取值范围**：不涉及。
  sub_graphs.[N].steps.[N]
    array<string>    **参数解释**：子图step成员。
  duration
    string    **参数解释**：执行的时长。
    **取值范围**：不涉及。
  events.[N]
    array<string>    **参数解释**：执行的事件。
  labels.[N]
    array<string>    **参数解释**：为执行记录设置的标签。
  data_requirements.[N].name
    string    **参数解释**：训练数据的名称。
    **取值范围**：不涉及。
  data_requirements.[N].type
    string    **参数解释**：数据来源类型。
    **取值范围**：枚举值如下：
    - dataset：数据集
    - obs：OBS
    - swr：SWR
    - model_list：AI应用列表
    - label_task：标注任务
    - service：在线服务
  data_requirements.[N].conditions.[N].attribute
    string    **参数解释**：条件属性，参数的某个字段值。
    **取值范围**：不涉及。
  data_requirements.[N].conditions.[N].operator
    string    **参数解释**：操作。
    **取值范围**：不涉及。
  data_requirements.[N].conditions.[N].value
    object    **参数解释**：取值。
  data_requirements.[N].value.{*}
    object    **参数解释**：数据的值。
  data_requirements.[N].used_steps.[N]
    array<string>    **参数解释**：使用了这条数据的工作流节点。
  data_requirements.[N].delay
    boolean    **参数解释**：延时参数标记。
    **取值范围**：
    - true：延时
    - false：不延时
  parameters.[N].name
    string    **参数解释**：Workflow工作流配置参数的名称。
    **取值范围**：不涉及。
  parameters.[N].type
    string    **参数解释**：参数的类型。
    **取值范围**：枚举值如下:
    - str：字符串
    - int：整型
    - bool：布尔类型
    - float：浮点型
  parameters.[N].description
    string    **参数解释**：Workflow工作流配置参数的描述。
    **取值范围**：不涉及。
  parameters.[N].example
    object    **参数解释**：Workflow工作流配置参数的样例。
  parameters.[N].delay
    boolean    **参数解释**：是否为延迟输入的参数。
    **取值范围**：
    - true：是
    - false：否
  parameters.[N].default
    object    **参数解释**：配置参数的默认值。
  parameters.[N].value
    object    **参数解释**：参数值。
  parameters.[N].enum.[N]
    array<object>    **参数解释**：Workflow工作流配置参数的枚举项。
  parameters.[N].used_steps.[N]
    array<string>    **参数解释**：使用这个参数的工作流节点。
  parameters.[N].format
    string    **参数解释**：数据格式。
    **取值范围**：不涉及。
  parameters.[N].constraint.{*}
    object    **参数解释**：限制条件。
  policies.use_cache
    boolean    **参数解释**：是否使用缓存。
    **取值范围**：
    - true：使用缓存
    - false：不使用缓存
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
