# ListWorkflows

展示Workflow工作流列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    string    query    工作流描述信息。
  --labels
    optional    string    query    工作流标签。
  --limit
    optional    string    query    分页参数limit，表示单次查询的条目数上限。假如要查询20~29条记录，offset为20，limit为10。
  --name
    optional    string    query    工作流名称。
  --offset
    optional    string    query    分页参数offset，表示单次查询的条目偏移数量。假如要查询20~29条记录，offset为20，limit为10。
  --search_type
    optional    string    query    过滤方式。可选值如下：
    - equal表示精确匹配。
    - contain表示模糊匹配。
    
    具体过滤的字段，由各个接口额外定义参数。例如Workflow支持按照名称（name）进行过滤，则相应的过滤字段为name。name=workflow&search_type=contain表示查询名称中含有Workflow字样的所有工作流。
  --sort_by
    optional    string    query    排序依据字段，例如sort_by=create_time，则表示以条目的创建时间进行排序。
  --status
    optional    string    query    工作流状态。
  --template_id
    optional    string    query    工作流模板ID。
```

## 请求示例

1. 执行 `hcloud ModelArts ListWorkflows --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListWorkflows --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ModelArts ListWorkflows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询到当前用户名下的所有Workflow总数。
  count
    integer    查询到当前用户名下的所有符合查询条件的Workflow总数。
  items.[N].name
    string    Workflow工作流名称，1到64位只包含中英文、数字、空格、下划线（_）和中划线（-），并且以中英文开头。
  items.[N].workflow_id
    string    Workflow工作流ID。创建工作流时后台自动生成。
  items.[N].created_at
    string    Workflow工作流的创建时间。
  items.[N].description
    string    Workflow工作流的描述信息。
  items.[N].steps.[N].name
    string    Workflow工作流节点的名称，在一个DAG中唯一，1到64位只包含中英文，数字，空格，下划线（_）和中划线（-），并且以中英文开头。
  items.[N].steps.[N].type
    string    节点的类型，枚举值如下:
    - job 训练
    - labeling 标注
    - release_dataset 数据集发布
    - model 模型发布
    - service 服务部署
    - mrs_job MRS作业
    - dataset_import 数据集导入
    - create_dataset 创建数据集
  items.[N].steps.[N].inputs.[N].name
    string    输入数据的名称，支持1到64位只包含英文、数字、下划线（_）和中划线（-）的字符。
  items.[N].steps.[N].inputs.[N].type
    string    输入项类型。枚举值如下：
    - dataset：数据集
    - obs：OBS
    - data_selector：数据选择
  items.[N].steps.[N].inputs.[N].data
    object    输入项数据。
  items.[N].steps.[N].inputs.[N].value
    object    输入项的值。
  items.[N].steps.[N].outputs.[N].name
    string    输出数据的名称。
  items.[N].steps.[N].outputs.[N].type
    string    输出项类型。枚举值如下：
    - obs：OBS
    - model：AI应用元模型
  items.[N].steps.[N].outputs.[N].config.{*}
    object    输出配置。
  items.[N].steps.[N].created_at
    string    节点的创建时间。
  items.[N].steps.[N].title
    string    工作流节点标题。
  items.[N].steps.[N].description
    string    节点的描述信息。
  items.[N].steps.[N].properties.{*}
    object    节点属性。
  items.[N].steps.[N].depend_steps.[N]
    array<string>    运行依赖的前置节点。
  items.[N].steps.[N].conditions.[N].type
    string    判断类型，例如==（等于）、!=（不等于）、>（大于）、>=（大于等于）、<（小于）、<=（小于等于）、in（包含）、or（或）。
  items.[N].steps.[N].conditions.[N].left
    object    节点执行条件为true时的分支。
  items.[N].steps.[N].conditions.[N].right
    object    节点执行条件为false时的分支。
  items.[N].steps.[N].if_then_steps.[N]
    array<string>    条件节点分支。
  items.[N].steps.[N].else_then_steps.[N]
    array<string>    条件节点另一分支。
  items.[N].steps.[N].policy.poll_interval_seconds
    string    节点执行间隔。
  items.[N].steps.[N].policy.max_execution_minutes
    string    最大执行时间。
  items.[N].user_name
    string    创建Workflow工作流的用户名。
  items.[N].workspace_id
    string    工作空间ID。
  items.[N].data_requirements.[N].name
    string    训练数据的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  items.[N].data_requirements.[N].type
    string    数据来源类型。枚举值如下：
    - dataset：数据集
    - obs：OBS
    - swr：SWR
    - model_list：AI应用列表
    - label_task：标注任务
    - service：在线服务
  items.[N].data_requirements.[N].conditions.[N].attribute
    string    条件属性，参数的某个字段值。
  items.[N].data_requirements.[N].conditions.[N].operator
    string    操作，当前只支持equal操作。
  items.[N].data_requirements.[N].conditions.[N].value
    object    取值。
  items.[N].data_requirements.[N].value.{*}
    object    数据的值。
  items.[N].data_requirements.[N].used_steps.[N]
    array<string>    使用了这条数据的工作流节点。
  items.[N].data_requirements.[N].delay
    boolean    延时参数标记。
  items.[N].data.[N].name
    string    训练数据的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  items.[N].data.[N].type
    string    数据来源的类型，可选值为dataset、obs、swr、model、label_task、service、image。
  items.[N].data.[N].value.{*}
    object    数据的值。
  items.[N].data.[N].used_steps.[N]
    array<string>    使用数据的节点。
  items.[N].parameters.[N].name
    string    Workflow工作流配置参数的名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  items.[N].parameters.[N].type
    string    参数的类型，枚举值如下:
    - str：字符串
    - int：整型
    - bool：布尔类型
    - float：浮点型
  items.[N].parameters.[N].description
    string    Workflow工作流配置参数的描述。
  items.[N].parameters.[N].example
    object    Workflow工作流配置参数的样例。
  items.[N].parameters.[N].delay
    boolean    是否为延迟输入的参数，默认为否。
  items.[N].parameters.[N].default
    object    配置参数的默认值。
  items.[N].parameters.[N].value
    object    参数值。
  items.[N].parameters.[N].enum.[N]
    array<string>    Workflow工作流配置参数的枚举项。
  items.[N].parameters.[N].used_steps.[N]
    array<string>    使用这个参数的工作流节点。
  items.[N].parameters.[N].format
    string    数据格式。
  items.[N].parameters.[N].constraint.{*}
    object    限制条件。
  items.[N].source_workflow_id
    string    从指定Workflow工作流进行复制。通过复制来创建Workflow时必填。
  items.[N].gallery_subscription.content_id
    string    资产ID。
  items.[N].gallery_subscription.version_id
    string    版本ID。
  items.[N].gallery_subscription.expired_at
    string    超期时间。
  items.[N].latest_execution.execution_id
    string    工作流执行ID。
  items.[N].latest_execution.created_at
    string    工作流执行的创建时间。
  items.[N].latest_execution.status
    string    工作流状态。
  items.[N].latest_execution.running_steps.[N]
    array<string>    运行的节点。
  items.[N].latest_execution.current_steps.[N]
    array<string>    当前节点。
  items.[N].latest_execution.duration
    integer    运行时长。
  items.[N].run_count
    integer    工作流的已运行次数。
  items.[N].param_ready
    boolean    当前工作流的必选参数是否都已填完。
  items.[N].source
    string    工作流来源，可选值为ai_gallery，表示工作流是从AI Gallery导入的。
  items.[N].storages.[N].name
    string    工作流存储的名称。填写1-64位，只包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  items.[N].storages.[N].type
    string    工作流存储的类型，当前只支持obs。
  items.[N].storages.[N].path
    string    统一存储的根路径，当前只支持OBS路径。
  items.[N].labels.[N]
    array<string>    为Workflow工作流设置的标签。
  items.[N].assets.[N].name
    string    资产名称。
  items.[N].assets.[N].type
    string    资产类型，枚举如下:
    - algorithm：算法
    - algorithm2：新算法
    - model：模型算法
  items.[N].assets.[N].content_id
    string    资产ID，可在AI Gallery中获取。
  items.[N].assets.[N].subscription_id
    string    订阅ID，可在AI Gallery中获取。
  items.[N].assets.[N].expired_at
    string    超期时间。
  items.[N].sub_graphs.[N].name
    string    子图名称。
  items.[N].sub_graphs.[N].steps.[N]
    array<string>    子图step成员。
  items.[N].extend.{*}
    object    计费工作流使用的拓展字段。
  items.[N].policy.use_scene
    string    使用场景。
  items.[N].policy.scene_id
    string    场景ID。
  items.[N].policy.scenes.[N].id
    string    场景ID。
  items.[N].policy.scenes.[N].name
    string    场景名称。
  items.[N].policy.scenes.[N].steps.[N]
    array<string>    节点列表。
  items.[N].with_subscription
    boolean    工作流SMN消息订阅开关，默认为false，表示关闭消息订阅开关。
  items.[N].smn_switch
    boolean    SMN开关。
  items.[N].subscription_id
    string    SMN消息订阅ID。
  items.[N].exeml_template_id
    string    自动学习模板ID。
  items.[N].last_modified_at
    string    最近一次修改的时间。
  items.[N].package.package_id
    string    资源包的UUID。
  items.[N].package.status
    string    资源包状态。
  items.[N].package.pool_id
    string    资源池ID。
  items.[N].package.service_id
    string    服务ID。
  items.[N].package.workflow_id
    string    Workflow工作流ID。
  items.[N].package.order.id
    string    订阅ID。
  items.[N].package.order.sku.code
    string    计费码。
  items.[N].package.order.sku.period
    string    计费时期。
  items.[N].package.order.sku.queries_limit
    integer    查询次数。
  items.[N].package.order.sku.price
    number    价格。
  items.[N].package.order.sku_count
    string    订阅计数。
  items.[N].package.consume_limit
    integer    订阅限制。
  items.[N].package.current_consume
    integer    当前订阅。
  items.[N].package.current_date
    string    当前时间。
  items.[N].package.limit_enable
    boolean    限制标记。
  items.[N].package.created_at
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
