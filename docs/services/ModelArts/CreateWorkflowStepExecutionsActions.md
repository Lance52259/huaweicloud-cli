# CreateWorkflowStepExecutionsActions

本接口支持对Workflow StepExecution进行重试、停止和继续操作。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/workflows/{{workflow_id}}/executions/{{execution_id}}/step-executions/{{step_execution_id}}/actions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    string    path    工作流执行ID。
  --step_execution_id
    required    string    path    工作流的一次执行中一个节点的执行ID。
  --workflow_id
    required    string    path    工作流的ID。
  --action_name
    required    string    body    操作名称，枚举如下:
     - retry 重试
     - stop 停止
     - continue 继续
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateWorkflowStepExecutionsActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateWorkflowStepExecutionsActions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_name": "retry：重试",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateWorkflowStepExecutionsActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  step_name
    string    **参数解释**：节点的名称，在一个DAG中唯一。
    **取值范围**：不涉及。
  execution_name
    string    **参数解释**：执行记录的名称。
    **取值范围**：不涉及。
  name
    string    **参数解释**：执行记录与节点的组合名称。
    **取值范围**：不涉及。
  uuid
    string    **参数解释**：唯一标识uuid。创建节点执行时，后台自动生成。
    **取值范围**：不涉及。
  execution_uuid
    string    **参数解释**：执行记录的UUID。
    **取值范围**：不涉及。
  created_at
    string    **参数解释**：Execution执行的创建时间。
    **取值范围**：不涉及。
  updated_at
    string    **参数解释**：Execution执行的更新时间。
    **取值范围**：不涉及。
  duration
    integer    **参数解释**：Execution执行的运行时长。
    **取值范围**：不涉及。
  type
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
  instance_id
    string    **参数解释**：实例ID。
    **取值范围**：不涉及。
  status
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
  inputs.[N].name
    string    **参数解释**：输入数据的名称。
    **取值范围**：不涉及。
  inputs.[N].type
    string    **参数解释**：输入项类型。
    **取值范围**：枚举值如下：
    - dataset：数据集
    - obs：OBS
    - data_selector：数据选择
  inputs.[N].data
    object    **参数解释**：输入项数据。
  inputs.[N].value
    object    **参数解释**：输入项的值。
  outputs.[N].name
    string    **参数解释**：输出数据的名称。
    **取值范围**：不涉及。
  outputs.[N].type
    string    **参数解释**：输出项类型。
    **取值范围**：枚举值如下：
    - obs：OBS
    - model：AI应用元模型
  outputs.[N].config.{*}
    object    **参数解释**：输出配置。
  step_uuid
    string    **参数解释**：节点的UUID，唯一性标识。
    **取值范围**：不涉及。
  properties.{*}
    string    **参数解释**：节点的属性。
  events.[N]
    array<string>    **参数解释**：节点发生的事件。
  error_info.error_code
    string    **参数解释**：错误码。
    **取值范围**：不涉及。
  error_info.error_message
    string    **参数解释**：错误信息。
    **取值范围**：不涉及。
  policy.execution_policy
    string    **参数解释**：执行策略，
    **取值范围**：可选值如下：
    - retry：重试
    - stop：停止
    - continue：继续运行
  policy.use_cache
    boolean    **参数解释**：是否使用的是缓存。
    **取值范围**：
    - true：是缓存
    - false：不是缓存
  conditions_execution.result
    string    **参数解释**：执行结果。
    **取值范围**：不涉及。
  conditions_execution.metric_list.[N].key
    string    度量信息metric的key。
  conditions_execution.metric_list.[N].value
    object    度量信息metric的值。
  step_title
    string    **参数解释**：节点标题。
    **取值范围**：不涉及。
  conditions.[N].type
    string    **参数解释**：判断类型，例如==（等于）、!=（不等于）、>（大于）、>=（大于等于）、<（小于）、<=（小于等于）、in（包含）、or（或）。
    **取值范围**：不涉及。
  conditions.[N].left
    object    **参数解释**：节点执行条件为true时的分支。
  conditions.[N].right
    object    **参数解释**：节点执行条件为false时的分支。
```

## 输出示例

### 成功响应示例（HTTP 201）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
