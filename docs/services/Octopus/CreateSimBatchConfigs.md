# CreateSimBatchConfigs

A DRF ViewSet for BatchConfig.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/pm/batch-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_name
    required    string    body    算法名称
  --batch_size
    required    integer    body    任务数量
  --builtins_evaluation
    required    boolean    body    是否使用内置评测
  --created_at
    required    number    body    -
  --duration
    required    string    body    子任务最大运行时长
  --evaluation_info
    required    object    body    评测配置信息
  --evaluation_info.config
    required    object    body    内置评测配置信息
  --evaluation_info.config.id
    required    integer    body    项目id
  --evaluation_info.config.name
    required    string    body    项目名称
  --evaluation_info.image
    required    object    body    镜像信息
  --evaluation_info.image.id
    required    integer    body    项目id
  --evaluation_info.image.image_id
    required    integer    body    镜像id
  --evaluation_info.image.image_version
    required    string    body    镜像版本
  --evaluation_info.image.name
    required    string    body    项目名称
  --id
    required    integer    body    -
  --name
    required    string    body    名称
  --repeat_times
    required    integer    body    重复运行次数
  --scenarios
    required    object    body    场景信息
  --updated_at
    required    number    body    -
  --url
    required    string    body    -
  --algorithm
    optional    string    body    关联算法项目
  --custom_evaluation_image
    optional    string    body    关联评测镜像
  --custom_simulator_image_id
    optional    integer    body    镜像管理中的仿真器镜像的版本id
  --datahub
    optional    boolean    body    是否使用datahub
  --description
    optional    string    body    描述
  --evaluations.[N]
    optional    array<string>    body    关联评测管理项目
  --msg_notify_method
    optional    object    body    消息通知
  --msg_notify_method.mail.[N]
    optional    array<string>    body    消息通知邮箱
  --passing_score
    optional    integer    body    融合评测通过分数
  --priority
    optional    integer    body    优先级,取值越大，优先级越高。
    
    * `120` - S
    * `100` - A
    * `80` - B
    * `60` - C
    * `40` - D
  --record_mode
    optional    integer    body    录制模式
    
    * `0` - 不录制
    * `1` - 录制
  --scenario_set_id
    optional    integer    body    景资源组ID
  --scenario_type
    optional    integer    body    场景资源类型
  --scenarios.generalization_ids.[N]
    optional    array<integer>    body    泛化任务id信息
  --scenarios.group_ids.[N]
    optional    array<integer>    body    场景库id信息
  --scenarios.suit_ids.[N]
    optional    array<integer>    body    测试套件id信息
  --simulator_name
    optional    string    body    仿真器名称,取值范围:A,B,C,D,E
  --triggerable
    optional    boolean    body    是否可通过流水线功能触发
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSimBatchConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimBatchConfigs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "algorithm": "value",
    "algorithm_name": "value",
    "batch_size": 1,
    "builtins_evaluation": true,
    "created_at": 1,
    "custom_evaluation_image": "value",
    "custom_simulator_image_id": 1,
    "datahub": true,
    "description": "value",
    "duration": "value",
    "evaluation_info": {
      "config": {
        "id": 1,
        "name": "value"
      },
      "image": {
        "id": 1,
        "image_id": 1,
        "image_version": "value",
        "name": "value"
      }
    },
    "evaluations": [
      {}
    ],
    "id": 1,
    "msg_notify_method": {
      "mail": [
        {}
      ]
    },
    "name": "value",
    "passing_score": 1,
    "priority": 1,
    "record_mode": 1,
    "repeat_times": 1,
    "scenario_set_id": 1,
    "scenario_type": 1,
    "scenarios": {
      "generalization_ids": [
        {}
      ],
      "group_ids": [
        {}
      ],
      "suit_ids": [
        {}
      ]
    },
    "simulator_name": "value",
    "triggerable": true,
    "updated_at": 1,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateSimBatchConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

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
