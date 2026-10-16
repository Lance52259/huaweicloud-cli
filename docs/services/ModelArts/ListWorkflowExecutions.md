# ListWorkflowExecutions

查询Workflow下的执行记录列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/{{workflow_id}}/executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    工作流的ID。
  --labels
    optional    string    query    执行记录标签。
  --limit
    optional    string    query    分页参数limit，表示单次查询的条目数上限。假如要查询20~29条记录，offset为20，limit为10。
  --offset
    optional    string    query    分页参数offset，表示单次查询的条目偏移数量。假如要查询20~29条记录，offset为20，limit为10。
  --order
    optional    string    query    排序的方式。该字段必须与sort_by同时使用。
    缺省值: desc
    枚举值：
    - asc：表示升序排列，
    - desc：降序排列。
  --scene_id
    optional    string    query    场景ID。
  --sort_by
    optional    string    query    排序依据字段，例如sort_by=create_time，则表示以条目的创建时间进行排序。
  --status
    optional    string    query    执行记录状态。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ListWorkflowExecutions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListWorkflowExecutions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ModelArts ListWorkflowExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  count
    integer    返回个数。
  items.[N].created_at
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
  items.[N].name
    string    **参数解释**：执行记录名称。
    **取值范围**：不涉及。
  items.[N].execution_id
    string    **参数解释**：工作流执行ID。[获取方法请参见[获取Execution列表](ListWorkflowExecutions.xml)。](tag:hc)。
    **取值范围**：不涉及。
  items.[N].description
    string    **参数解释**：执行记录描述。
    **取值范围**：不涉及。
  items.[N].status
    string    **参数解释**：执行记录状态。
    **取值范围**：枚举值如下：
    - init：初始化
    - running：运行中
    - completed：运行成功
    - stopped：已停止
    - abnormal：异常
  items.[N].workspace_id
    string    **参数解释**：工作空间ID。获取方法请参见[查询工作空间列表](ListWorkspace.xml)。
    **取值范围**：不涉及。
  items.[N].workflow_id
    string    **参数解释**：Workflow工作流ID。
    **取值范围**：不涉及。
  items.[N].workflow_name
    string    **参数解释**：工作流名称。
    **取值范围**：不涉及。
  items.[N].scene_id
    string    **参数解释**：自定义场景ID，[获取方法请参见[查询工作流执行记录列表](CreateWorkflow.xml)](tag:hc)。
    **取值范围**：不涉及。
  items.[N].scene_name
    string    **参数解释**：自定义场景名称。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].step_name
    string    **参数解释**：节点的名称，在一个DAG中唯一。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].execution_name
    string    **参数解释**：执行记录的名称。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].name
    string    **参数解释**：执行记录与节点的组合名称。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].uuid
    string    **参数解释**：唯一标识uuid。创建节点执行时，后台自动生成。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].execution_uuid
    string    **参数解释**：执行记录的UUID。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].created_at
    string    **参数解释**：Execution执行的创建时间。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].updated_at
    string    **参数解释**：Execution执行的更新时间。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].duration
    integer    **参数解释**：Execution执行的运行时长。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].type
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
  items.[N].steps_execution.[N].instance_id
    string    **参数解释**：实例ID。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].status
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
  items.[N].steps_execution.[N].inputs.[N].name
    string    **参数解释**：输入数据的名称。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].inputs.[N].type
    string    **参数解释**：输入项类型。
    **取值范围**：枚举值如下：
    - dataset：数据集
    - obs：OBS
    - data_selector：数据选择
  items.[N].steps_execution.[N].inputs.[N].data
    object    **参数解释**：输入项数据。
  items.[N].steps_execution.[N].inputs.[N].value
    object    **参数解释**：输入项的值。
  items.[N].steps_execution.[N].outputs.[N].name
    string    **参数解释**：输出数据的名称。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].outputs.[N].type
    string    **参数解释**：输出项类型。
    **取值范围**：枚举值如下：
    - obs：OBS
    - model：AI应用元模型
  items.[N].steps_execution.[N].outputs.[N].config.{*}
    object    **参数解释**：输出配置。
  items.[N].steps_execution.[N].step_uuid
    string    **参数解释**：节点的UUID，唯一性标识。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].properties.{*}
    string    **参数解释**：节点的属性。
  items.[N].steps_execution.[N].events.[N]
    array<string>    **参数解释**：节点发生的事件。
  items.[N].steps_execution.[N].error_info.error_code
    string    **参数解释**：错误码。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].error_info.error_message
    string    **参数解释**：错误信息。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].policy.execution_policy
    string    **参数解释**：执行策略，
    **取值范围**：可选值如下：
    - retry：重试
    - stop：停止
    - continue：继续运行
  items.[N].steps_execution.[N].policy.use_cache
    boolean    **参数解释**：是否使用的是缓存。
    **取值范围**：
    - true：是缓存
    - false：不是缓存
  items.[N].steps_execution.[N].conditions_execution.result
    string    **参数解释**：执行结果。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].conditions_execution.metric_list.[N].key
    string    度量信息metric的key。
  items.[N].steps_execution.[N].conditions_execution.metric_list.[N].value
    object    度量信息metric的值。
  items.[N].steps_execution.[N].step_title
    string    **参数解释**：节点标题。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].conditions.[N].type
    string    **参数解释**：判断类型，例如==（等于）、!=（不等于）、>（大于）、>=（大于等于）、<（小于）、<=（小于等于）、in（包含）、or（或）。
    **取值范围**：不涉及。
  items.[N].steps_execution.[N].conditions.[N].left
    object    **参数解释**：节点执行条件为true时的分支。
  items.[N].steps_execution.[N].conditions.[N].right
    object    **参数解释**：节点执行条件为false时的分支。
  items.[N].sub_graphs.[N].name
    string    **参数解释**：子图名称。
    **取值范围**：不涉及。
  items.[N].sub_graphs.[N].steps.[N]
    array<string>    **参数解释**：子图step成员。
  items.[N].duration
    string    **参数解释**：执行的时长。
    **取值范围**：不涉及。
  items.[N].events.[N]
    array<string>    **参数解释**：执行的事件。
  items.[N].labels.[N]
    array<string>    **参数解释**：为执行记录设置的标签。
  items.[N].data_requirements.[N].name
    string    **参数解释**：训练数据的名称。
    **取值范围**：不涉及。
  items.[N].data_requirements.[N].type
    string    **参数解释**：数据来源类型。
    **取值范围**：枚举值如下：
    - dataset：数据集
    - obs：OBS
    - swr：SWR
    - model_list：AI应用列表
    - label_task：标注任务
    - service：在线服务
  items.[N].data_requirements.[N].conditions.[N].attribute
    string    **参数解释**：条件属性，参数的某个字段值。
    **取值范围**：不涉及。
  items.[N].data_requirements.[N].conditions.[N].operator
    string    **参数解释**：操作。
    **取值范围**：不涉及。
  items.[N].data_requirements.[N].conditions.[N].value
    object    **参数解释**：取值。
  items.[N].data_requirements.[N].value.{*}
    object    **参数解释**：数据的值。
  items.[N].data_requirements.[N].used_steps.[N]
    array<string>    **参数解释**：使用了这条数据的工作流节点。
  items.[N].data_requirements.[N].delay
    boolean    **参数解释**：延时参数标记。
    **取值范围**：
    - true：延时
    - false：不延时
  items.[N].parameters.[N].name
    string    **参数解释**：Workflow工作流配置参数的名称。
    **取值范围**：不涉及。
  items.[N].parameters.[N].type
    string    **参数解释**：参数的类型。
    **取值范围**：枚举值如下:
    - str：字符串
    - int：整型
    - bool：布尔类型
    - float：浮点型
  items.[N].parameters.[N].description
    string    **参数解释**：Workflow工作流配置参数的描述。
    **取值范围**：不涉及。
  items.[N].parameters.[N].example
    object    **参数解释**：Workflow工作流配置参数的样例。
  items.[N].parameters.[N].delay
    boolean    **参数解释**：是否为延迟输入的参数。
    **取值范围**：
    - true：是
    - false：否
  items.[N].parameters.[N].default
    object    **参数解释**：配置参数的默认值。
  items.[N].parameters.[N].value
    object    **参数解释**：参数值。
  items.[N].parameters.[N].enum.[N]
    array<object>    **参数解释**：Workflow工作流配置参数的枚举项。
  items.[N].parameters.[N].used_steps.[N]
    array<string>    **参数解释**：使用这个参数的工作流节点。
  items.[N].parameters.[N].format
    string    **参数解释**：数据格式。
    **取值范围**：不涉及。
  items.[N].parameters.[N].constraint.{*}
    object    **参数解释**：限制条件。
  items.[N].policies.use_cache
    boolean    **参数解释**：是否使用缓存。
    **取值范围**：
    - true：使用缓存
    - false：不使用缓存
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
