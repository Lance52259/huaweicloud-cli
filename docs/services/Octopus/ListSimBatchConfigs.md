# ListSimBatchConfigs

A DRF ViewSet for BatchConfig.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/batch-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_id
    optional    integer    query    算法id
  --algorithm_name
    optional    string    query    算法名称
  --builtins_algorithm
    optional    boolean    query    仿真器内置算法
  --custom_evaluation_image_id
    optional    integer    query    自定义评测镜像id
  --custom_simulator_image_id
    optional    integer    query    自定义仿真器镜像id
  --description
    optional    string    query    描述
  --evaluation_id
    optional    integer    query    评测id
  --evaluation_name
    optional    string    query    评测名称
  --evaluations.[N]
    optional    array<integer>    query    -
  --generalization_id
    optional    integer    query    泛化任务id
  --group_id
    optional    integer    query    场景库id
  --id
    optional    integer    query    -
  --limit
    optional    integer    query    Number of results to return per page.
  --name
    optional    string    query    -
  --offset
    optional    integer    query    The initial index from which to return the results.
  --ordering
    optional    string    query    Which field to use when ordering the results.
  --search
    optional    string    query    A search term.
  --suit_id
    optional    integer    query    测试套件id
  --triggerable
    optional    boolean    query    是否可通过流水线功能触发
```

## 请求示例

1. 执行 `hcloud Octopus ListSimBatchConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimBatchConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_id": 1,
    "algorithm_name": "value",
    "builtins_algorithm": true,
    "custom_evaluation_image_id": 1,
    "custom_simulator_image_id": 1,
    "description": "value",
    "evaluation_id": 1,
    "evaluation_name": "value",
    "evaluations.[N]": [
      "value1"
    ],
    "generalization_id": 1,
    "group_id": 1,
    "id": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "ordering": "value",
    "search": "value",
    "suit_id": 1,
    "triggerable": true
  }
}
```

```bash
hcloud Octopus ListSimBatchConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  next
    string    -
  previous
    string    -
  results
    array    -
  results.algorithm
    string    关联算法项目
  results.algorithm_name
    string    算法名称
  results.batch_size
    integer    任务数量
  results.builtins_evaluation
    boolean    是否使用内置评测
  results.created_at
    number    -
  results.custom_evaluation_image
    string    关联评测镜像
  results.custom_simulator_image_id
    integer    镜像管理中的仿真器镜像的版本id
  results.datahub
    boolean    是否使用datahub
  results.description
    string    描述
  results.duration
    string    子任务最大运行时长
  results.evaluation_info
    object    评测配置信息
  results.evaluation_info.config
    object    内置评测配置信息
  results.evaluation_info.config.id
    integer    项目id
  results.evaluation_info.config.name
    string    项目名称
  results.evaluation_info.image
    object    镜像信息
  results.evaluation_info.image.id
    integer    项目id
  results.evaluation_info.image.image_id
    integer    镜像id
  results.evaluation_info.image.image_version
    string    镜像版本
  results.evaluation_info.image.name
    string    项目名称
  results.evaluations
    array    关联评测管理项目
  results.id
    integer    -
  results.msg_notify_method
    object    消息通知
  results.msg_notify_method.mail
    array    消息通知邮箱
  results.name
    string    名称
  results.passing_score
    integer    融合评测通过分数
  results.priority
    object    优先级,取值越大，优先级越高。
    
    * `120` - S
    * `100` - A
    * `80` - B
    * `60` - C
    * `40` - D
  results.record_mode
    object    录制模式
    
    * `0` - 不录制
    * `1` - 录制
  results.repeat_times
    integer    重复运行次数
  results.scenario_set_id
    integer    景资源组ID
  results.scenario_type
    integer    场景资源类型
  results.scenarios
    object    场景信息
  results.scenarios.generalization_ids
    array    泛化任务id信息
  results.scenarios.group_ids
    array    场景库id信息
  results.scenarios.suit_ids
    array    测试套件id信息
  results.simulator_name
    string    仿真器名称,取值范围:A,B,C,D,E
  results.triggerable
    boolean    是否可通过流水线功能触发
  results.updated_at
    number    -
  results.url
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next": "string",
  "previous": "string",
  "results": [
    {
      "algorithm": "string",
      "algorithm_name": "string",
      "batch_size": 0,
      "builtins_evaluation": true,
      "created_at": 0,
      "custom_evaluation_image": "string",
      "custom_simulator_image_id": 0,
      "datahub": true,
      "description": "string",
      "duration": "string",
      "evaluation_info": {
        "config": {
          "id": 0,
          "name": "string"
        },
        "image": {
          "id": 0,
          "image_id": 0,
          "image_version": "string",
          "name": "string"
        }
      },
      "evaluations": [
        "string"
      ],
      "id": 0,
      "msg_notify_method": {
        "mail": [
          "string"
        ]
      },
      "name": "string",
      "passing_score": 0,
      "priority": {},
      "record_mode": {},
      "repeat_times": 0,
      "scenario_set_id": 0,
      "scenario_type": 0,
      "scenarios": {
        "generalization_ids": [
          0
        ],
        "group_ids": [
          0
        ],
        "suit_ids": [
          0
        ]
      },
      "simulator_name": "string",
      "triggerable": true,
      "updated_at": 0,
      "url": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
