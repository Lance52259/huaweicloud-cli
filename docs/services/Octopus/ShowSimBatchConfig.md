# ShowSimBatchConfig

A DRF ViewSet for BatchConfig.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/batch-configs/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    A unique integer value identifying this batch config.
```

## 请求示例

```bash
hcloud Octopus ShowSimBatchConfig --cli-profile=profileName --project_id=value --id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  algorithm
    string    关联算法项目
  algorithm_name
    string    算法名称
  batch_size
    integer    任务数量
  builtins_evaluation
    boolean    是否使用内置评测
  created_at
    number    -
  custom_evaluation_image
    string    关联评测镜像
  custom_simulator_image_id
    integer    镜像管理中的仿真器镜像的版本id
  datahub
    boolean    是否使用datahub
  description
    string    描述
  duration
    string    子任务最大运行时长
  evaluation_info
    object    评测配置信息
  evaluation_info.config
    object    内置评测配置信息
  evaluation_info.config.id
    integer    项目id
  evaluation_info.config.name
    string    项目名称
  evaluation_info.image
    object    镜像信息
  evaluation_info.image.id
    integer    项目id
  evaluation_info.image.image_id
    integer    镜像id
  evaluation_info.image.image_version
    string    镜像版本
  evaluation_info.image.name
    string    项目名称
  evaluations
    array    关联评测管理项目
  id
    integer    -
  msg_notify_method
    object    消息通知
  msg_notify_method.mail
    array    消息通知邮箱
  name
    string    名称
  passing_score
    integer    融合评测通过分数
  priority
    object    优先级,取值越大，优先级越高。
    
    * `120` - S
    * `100` - A
    * `80` - B
    * `60` - C
    * `40` - D
  record_mode
    object    录制模式
    
    * `0` - 不录制
    * `1` - 录制
  repeat_times
    integer    重复运行次数
  scenario_set_id
    integer    景资源组ID
  scenario_type
    integer    场景资源类型
  scenarios
    object    场景信息
  scenarios.generalization_ids
    array    泛化任务id信息
  scenarios.group_ids
    array    场景库id信息
  scenarios.suit_ids
    array    测试套件id信息
  simulator_name
    string    仿真器名称,取值范围:A,B,C,D,E
  triggerable
    boolean    是否可通过流水线功能触发
  updated_at
    number    -
  url
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
