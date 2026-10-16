# ListWorkflowStepExecution

查询指定工作流中各步骤的执行情况。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/{{workflow_id}}/step-executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    工作流的ID。
  --limit
    optional    integer    query    返回的数据条目数。
  --offset
    optional    integer    query    数据条目偏移量。
  --order
    optional    string    query    instance order
  --sort_by
    optional    string    query    排序依据字段，例如sort_by=create_time，则表示以条目的创建时间进行排序。
```

## 请求示例

1. 执行 `hcloud ModelArts ListWorkflowStepExecution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListWorkflowStepExecution --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value"
  }
}
```

```bash
hcloud ModelArts ListWorkflowStepExecution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：总数。
    **取值范围**：不涉及。
  count
    integer    **参数解释**：返回个数。
    **取值范围**：不涉及。
  items.[N].step_name
    string    **参数解释**：节点的名称，在一个DAG中唯一。
    **取值范围**：不涉及。
  items.[N].execution_name
    string    **参数解释**：执行记录的名称。
    **取值范围**：不涉及。
  items.[N].name
    string    **参数解释**：执行记录与节点的组合名称。
    **取值范围**：不涉及。
  items.[N].uuid
    string    **参数解释**：唯一标识uuid。创建节点执行时，后台自动生成。
    **取值范围**：不涉及。
  items.[N].execution_uuid
    string    **参数解释**：执行记录的UUID。
    **取值范围**：不涉及。
  items.[N].created_at
    string    **参数解释**：Execution执行的创建时间。
    **取值范围**：不涉及。
  items.[N].updated_at
    string    **参数解释**：Execution执行的更新时间。
    **取值范围**：不涉及。
  items.[N].duration
    integer    **参数解释**：Execution执行的运行时长。
    **取值范围**：不涉及。
  items.[N].type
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
  items.[N].instance_id
    string    **参数解释**：实例ID。
    **取值范围**：不涉及。
  items.[N].status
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
  items.[N].inputs.[N].name
    string    **参数解释**：输入数据的名称。
    **取值范围**：不涉及。
  items.[N].inputs.[N].type
    string    **参数解释**：输入项类型。
    **取值范围**：枚举值如下：
    - dataset：数据集
    - obs：OBS
    - data_selector：数据选择
  items.[N].inputs.[N].data
    object    **参数解释**：输入项数据。
  items.[N].inputs.[N].value
    object    **参数解释**：输入项的值。
  items.[N].outputs.[N].name
    string    **参数解释**：输出数据的名称。
    **取值范围**：不涉及。
  items.[N].outputs.[N].type
    string    **参数解释**：输出项类型。
    **取值范围**：枚举值如下：
    - obs：OBS
    - model：AI应用元模型
  items.[N].outputs.[N].config.{*}
    object    **参数解释**：输出配置。
  items.[N].step_uuid
    string    **参数解释**：节点的UUID，唯一性标识。
    **取值范围**：不涉及。
  items.[N].properties.{*}
    string    **参数解释**：节点的属性。
  items.[N].events.[N]
    array<string>    **参数解释**：节点发生的事件。
  items.[N].error_info.error_code
    string    **参数解释**：错误码。
    **取值范围**：不涉及。
  items.[N].error_info.error_message
    string    **参数解释**：错误信息。
    **取值范围**：不涉及。
  items.[N].policy.execution_policy
    string    **参数解释**：执行策略，
    **取值范围**：可选值如下：
    - retry：重试
    - stop：停止
    - continue：继续运行
  items.[N].policy.use_cache
    boolean    **参数解释**：是否使用的是缓存。
    **取值范围**：
    - true：是缓存
    - false：不是缓存
  items.[N].conditions_execution.result
    string    **参数解释**：执行结果。
    **取值范围**：不涉及。
  items.[N].conditions_execution.metric_list.[N].key
    string    度量信息metric的key。
  items.[N].conditions_execution.metric_list.[N].value
    object    度量信息metric的值。
  items.[N].step_title
    string    **参数解释**：节点标题。
    **取值范围**：不涉及。
  items.[N].conditions.[N].type
    string    **参数解释**：判断类型，例如==（等于）、!=（不等于）、>（大于）、>=（大于等于）、<（小于）、<=（小于等于）、in（包含）、or（或）。
    **取值范围**：不涉及。
  items.[N].conditions.[N].left
    object    **参数解释**：节点执行条件为true时的分支。
  items.[N].conditions.[N].right
    object    **参数解释**：节点执行条件为false时的分支。
  default_order
    string    **参数解释**：默认排序。
    **取值范围**：不涉及。
  compare_columns.parameters.[N]
    array<string>    **参数解释**：参数字段。
  compare_columns.metrics.[N]
    array<string>    **参数解释**：度量字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compare_columns": {},
  "count": 1,
  "default_order": "asc",
  "items": [
    {
      "created_at": "2022-04-22T10:29:50.313039+08:00",
      "duration": 188,
      "events": [
        "2022-04-22 10:29:51 change status from init to creating",
        "2022-04-22 10:29:52 change status from creating to created",
        "2022-04-22 10:29:53 change status from created to running",
        "2022-04-22 10:32:58 change status from running to completed"
      ],
      "execution_name": "execution-001",
      "execution_uuid": "f3007ba2-b70d-4dc9-9282-b9c17919c32d",
      "instance_id": "{\"job_id\":\"0fd1b230-f737-4ffc-a778-d252a889846b\"}",
      "name": "execution-001-training_job",
      "policy": {},
      "properties": {
        "algorithm": {
          "code_dir": "/automation-use-only/Original/TrainJob/TrainJob-v2/tensorflow2.1_cuda_10.1/06-CIFAR-VGG/",
          "command": "/home/ma-user/anaconda3/envs/TensorFlow-2.1/bin/python /home/ma-user/modelarts/user-job-dir/06-CIFAR-VGG/main1.py",
          "engine": {
            "image_url": "ei_modelarts_y00218826_05/tensorflow_2_1:train-tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64-roma-20211104202338-f258e59"
          }
        },
        "kind": "job",
        "metadata": {
          "name": "workflow-bfd177f267754f0486148acd684b8363",
          "workspace_id": "0"
        },
        "spec": {
          "resource": {
            "flavor_id": "modelarts.vm.cpu.8u",
            "node_count": 1,
            "policy": "regular"
          }
        }
      },
      "status": "completed",
      "step_name": "training_job",
      "step_title": "job_swr",
      "updated_at": "2022-04-22T10:32:58.485862+08:00",
      "uuid": "af6f746f-41c7-43e9-aecc-fced74f2062a"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
