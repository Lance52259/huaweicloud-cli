# ShowJob

获取作业详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Addition-Info
    optional    string    header    设置为LOG时，返回作业日志链接
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --job_id
    required    string    path    作业id
```

## 请求示例

```bash
hcloud eiHealth ShowJob/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    作业id
  name
    string    作业的名称
  description
    string    作业的描述
  labels.[N]
    array<string>    作业标签
  priority
    integer    作业的优先级
  timeout
    integer    作业执行超时时长
  output_dir
    string    压扁后的效果，即job运行的实际配置
  status
    string    作业运行状态
  create_time
    string    作业创建时间
  start_time
    string    **参数解释**：
    作业开始时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  finish_time
    string    作业完成时间
  failed_message
    string    作业运行失败描述信息，当作业执行失败时会返回
  failed_reason
    string    作业运行失败原因，当作业执行失败时会返回
  tool_info.tool_id
    string    作业依赖的组件id
  tool_info.tool_name
    string    作业依赖的组件名称
  tool_info.tool_version
    string    作业依赖的组件版本
  tool_info.tool_type
    string    作业依赖的组件类型，取值范围app|workflow
  tasks.[N].task_name
    string    子任务实际名称
  tasks.[N].display_name
    string    流程的子任务展示名称
  tasks.[N].output_dir
    string    子任务的输出存放路径
  tasks.[N].whole_output_dir
    string    子任务的完整输出路径，查看流程不会返回，查看作业时才会返回完整输出路径
  tasks.[N].io_acc_type
    string    子任务使用的IO加速类型，不填表示不使用；
  tasks.[N].resources.cpu
    string    cpu申请使用量，取值范围[0.1-128]，单位C，支持一位小数。对于应用，不填默认1C；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  tasks.[N].resources.cpu_type
    string    cpu架构类型，不填默认X86
  tasks.[N].resources.memory
    string    内存申请使用量，取值范围[0.1-3072]，单位G，支持一位小数。对于应用，不填默认1G；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  tasks.[N].resources.gpu_type
    string    gpu架构类型，取值范围 ' '|GPU|D910|D310。对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  tasks.[N].resources.gpu
    string    gpu申请使用量，取值范围[0-16]，仅支持整数，D910有特殊约束，申请数量需要是0,1,2,4,8。对于应用，不填默认0；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  tasks.[N].location.x
    number    子任务的画布横坐标
  tasks.[N].location.y
    number    子任务的画布纵坐标
  tasks.[N].inputs.[N].name
    string    子任务的参数名称，长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。需要和已有应用的参数名称一致。
  tasks.[N].inputs.[N].source
    string    子任务的参数类型，不填默认为MANUAL
  tasks.[N].inputs.[N].values.[N]
    array<string>    子任务的参数数值，根据参数类型进行合法性校验
  tasks.[N].outputs.[N].name
    string    子任务的参数名称，长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。需要和已有应用的参数名称一致。
  tasks.[N].outputs.[N].source
    string    子任务的参数类型，不填默认为MANUAL
  tasks.[N].outputs.[N].values.[N]
    array<string>    子任务的参数数值，根据参数类型进行合法性校验
  tasks.[N].app_info.app_id
    string    应用id
  tasks.[N].app_info.app_name
    string    应用名称
  tasks.[N].app_info.app_version
    string    应用版本
  tasks.[N].app_info.app_src_project_name
    string    应用来源项目名称
  tasks.[N].app_info.app_labels.[N]
    array<string>    应用标签
  tasks.[N].app_info.app_summary
    string    应用简述
  tasks.[N].app_info.app_description
    string    应用描述
  tasks.[N].app_info.app_image
    string    应用镜像
  tasks.[N].app_info.app_commands.[N]
    array<string>    任务使用到的应用自带的命令信息
  tasks.[N].app_info.app_input_parameters.[N].name
    string    参数名称，单个应用内唯一。取值范围：长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。
  tasks.[N].app_info.app_input_parameters.[N].description
    string    参数描述。取值范围：[0-255]
  tasks.[N].app_info.app_input_parameters.[N].required
    boolean    参数是否必须
  tasks.[N].app_info.app_input_parameters.[N].concurrent
    string    参数是否开启并发。当前支持vars_iter并发类型，不填表示未开启并发。
  tasks.[N].app_info.app_input_parameters.[N].type
    string    参数类型。取值：[STRING，FILE，DIRECTORY，ENUM]
  tasks.[N].app_info.app_input_parameters.[N].pattern
    string    提示用户参数填写的格式，取值范围：[0-64]。对于STRING类型，匹配字符串内容，比如后缀约束.fastq；对于ENUM类型，可以提示一定要在param_enum列表范围内取值；对于FILE类型，约束文件后缀类型；对于DIRECTORY类型，提示目录下需要包含哪些文件；
  tasks.[N].app_info.app_input_parameters.[N].values.[N]
    array<string>    参数取值 如填写，只支持填一项，根据参数类型进行不同的校验
  tasks.[N].app_info.app_input_parameters.[N].enum.[N]
    array<string>    枚举参数的取值列表，列表最大长度20，每一项字符串最长128。参数类型为ENUM时需要填此字段
  tasks.[N].app_info.app_output_parameters.[N].name
    string    参数名称，单个应用内唯一。取值范围：长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。
  tasks.[N].app_info.app_output_parameters.[N].description
    string    参数描述。取值范围：[0-255]
  tasks.[N].app_info.app_output_parameters.[N].required
    boolean    参数是否必须
  tasks.[N].app_info.app_output_parameters.[N].type
    string    参数类型。取值：[STRING，FILE，DIRECTORY，ENUM]
  tasks.[N].app_info.app_output_parameters.[N].pattern
    string    提示用户参数填写的格式，取值范围：[0-64]。对于STRING类型，匹配字符串内容，比如后缀约束.fastq；对于ENUM类型，可以提示一定要在param_enum列表范围内取值；对于FILE类型，约束文件后缀类型；对于DIRECTORY类型，提示目录下需要包含哪些文件；
  tasks.[N].app_info.app_output_parameters.[N].values.[N]
    array<string>    参数取值 如填写，只支持填一项，根据参数类型进行不同的校验
  tasks.[N].app_info.app_output_parameters.[N].enum.[N]
    array<string>    枚举参数的取值列表，列表最大长度20，每一项字符串最长128。参数类型为ENUM时需要填此字段
  tasks.[N].app_info.app_node_labels.[N]
    array<string>    计算节点标签
  tasks.[N].app_info.app_icon
    string    图标base64编码
  task_runtime_info.[N].task_name
    string    作业子任务名称
  task_runtime_info.[N].create_time
    string    作业子任务运行创建时间
  task_runtime_info.[N].finish_time
    string    作业子任务运行结束时间
  task_runtime_info.[N].actual_running_time
    integer    作业子任务实际运行时间
  task_runtime_info.[N].status
    string    作业子任务运行状态
  task_runtime_info.[N].sub_tasks.[N].sub_task_name
    string    作业子任务的并发实例名称
  task_runtime_info.[N].sub_tasks.[N].create_time
    string    作业子任务的并发实例运行创建时间
  task_runtime_info.[N].sub_tasks.[N].finish_time
    string    作业子任务的并发实例运行结束时间
  task_runtime_info.[N].sub_tasks.[N].actual_running_time
    integer    作业子任务的并发实例实际运行时间
  task_runtime_info.[N].sub_tasks.[N].status
    string    作业子任务的并发实例运行状态
  task_runtime_info.[N].sub_tasks.[N].log_storage_link
    string    作业日志存储链接
  task_runtime_info.[N].sub_tasks.[N].pod_create_time
    string    task的pod创建时间
  task_runtime_info.[N].sub_tasks.[N].pod_start_time
    string    task的pod启动时间
  task_runtime_info.[N].sub_tasks.[N].job_failed_times
    integer    task的cce job失败次数
  dag.{*}.{*}
    string    作业子步骤的依赖关系
  io_acc_expected_usage
    integer    作业使用的SFS-Turbo实例预期占用存储量，单位G，用于投递作业时评估当前加速实例余量是否充足
  io_acc_info.id
    string    io加速实例id
  io_acc_info.type
    string    io加速实例类型
  io_acc_info.space
    integer    io加速实例总容量
  io_acc_info.free_space
    number    io加速实例空闲容量
  node_labels.[N]
    array<string>    计算节点标签
  still_running_tasks.[N]
    array<string>    仍在运行中的子任务
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2021-01-30T02:53:26Z",
  "dag": {
    "app1-1": {}
  },
  "description": "description",
  "finish_time": "2021-01-30T02:53:26Z",
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
  "labels": [
    "labelA",
    "labelB"
  ],
  "name": "demo-job",
  "output_dir": "/job/task",
  "priority": 0,
  "status": "SUCCEEDED",
  "task_runtime_info": [
    {
      "actual_running_time": 100,
      "create_time": "2021-01-30T02:53:26Z",
      "finish_time": "2021-01-30T02:53:26Z",
      "status": "SUCCEEDED",
      "sub_tasks": [
        {
          "actual_running_time": 100,
          "create_time": "2021-01-30T02:53:26Z",
          "finish_time": "2021-01-30T02:53:26Z",
          "job_failed_times": 0,
          "pod_create_time": "2021-01-30T02:53:26Z",
          "pod_start_time": "2021-01-30T02:53:26Z",
          "status": "SUCCEEDED",
          "sub_task_name": "app1-1-0"
        }
      ],
      "task_name": "app1-1"
    }
  ],
  "tasks": [
    {
      "app_info": {
        "app_commands": [
          "echo eihealth;"
        ],
        "app_description": "description",
        "app_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
        "app_image": "gwj-test-01/busybox:latest",
        "app_input_parameters": [
          {
            "description": "parameter description",
            "enum": [
              "/test"
            ],
            "name": "dir-parameter",
            "pattern": "*.fastq",
            "required": true,
            "type": "DIRECTORY",
            "values": [
              "/test"
            ]
          }
        ],
        "app_labels": [
          "labelA",
          "labelB"
        ],
        "app_name": "demo-app",
        "app_output_parameters": [
          {
            "description": "parameter description",
            "name": "dir-parameter",
            "pattern": "*.fastq",
            "required": true,
            "type": "DIRECTORY",
            "values": [
              "/test"
            ]
          }
        ],
        "app_summary": "summary",
        "app_version": "1.0.0"
      },
      "display_name": "步骤1",
      "inputs": [
        {
          "name": "dir-parameter",
          "values": [
            "/test"
          ]
        }
      ],
      "io_acc_type": "SFS",
      "location": {
        "x": 100,
        "y": 100
      },
      "output_dir": "/task",
      "resources": {
        "cpu": "1C",
        "cpu_type": "X86",
        "gpu": 0,
        "gpu_type": "GPU",
        "memory": "1G"
      },
      "task_name": "app1-1",
      "whole_output_dir": "/workflow/task"
    }
  ],
  "timeout": 1440,
  "tool_info": {
    "tool_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
    "tool_name": "demo-workflow",
    "tool_type": "workflow",
    "tool_version": "1.0.0"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
