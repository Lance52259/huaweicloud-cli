# ExecuteJob

启动作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --name
    required    string    body    作业的名称，取值范围：[1,63]，允许大小写字母、数字、以及特殊字符中划线(-)
  --tool_id
    required    string    body    作业依赖的组件id，组件当前仅支持流程，取值范围[1,135]，支持大小写字母和数字。目前支持两种格式，特殊id：{流程名称}::{流程版本}::{源项目名称}；正常id：流程id
  --tool_type
    required    string    body    作业依赖的组件类型，仅支持填写workflow
  --description
    optional    string    body    作业的描述,取值范围：输入字符最大长度为255
  --io_acc_expected_usage
    optional    integer    body    作业使用的SFS-Turbo实例预期占用存储量，单位G，用于投递作业时评估当前加速实例余量是否充足
  --io_acc_id
    optional    string    body    作业使用的IO加速实例id，不填表示不使用
  --labels.[N]
    optional    array<string>    body    作业标签，取值范围[0,5]，单个标签最大长度32字符，支持中文、字母、数字、空格、下划线和中划线，且不能以空格开头或者结尾。
  --node_labels.[N]
    optional    array<string>    body    节点标签 取值范围[0,1]，单个标签最大长度63字符
  --output_dir
    optional    string    body    作业结果存储目录，不指定则在workflow的工作目录下生产job同名子目录，指定则已指定路径为准;输出路径必须以斜杠（/）开头且不能以斜杠（/）结尾，不能包含两个以上相邻的斜杠（/），不能包含以下特殊字符：\ : ; * ? < " > | 。其中单个文件夹名称不能以中划线（-）开头，不能以英文句号（.）或斜杠（/）或空格开头或结尾
  --priority
    optional    integer    body    作业的优先级,取值范围[0,9]，0最低，默认数值0
  --tasks.[N].inputs.[N].name
    optional    string    body    子任务的参数名称，长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。需要和已有应用的参数名称一致。
  --tasks.[N].inputs.[N].source
    optional    string    body    子任务的参数类型，不填默认为MANUAL
  --tasks.[N].inputs.[N].values.[N]
    optional    array<string>    body    子任务的参数数值，根据参数类型进行合法性校验
  --tasks.[N].io_acc_type
    optional    string    body    子任务使用的IO加速实例类型，不填表示不使用；
  --tasks.[N].output_dir
    optional    string    body    **参数解释**：
    子任务结果存储目录，默认为空。
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,128]。
    **默认取值**：
    不涉及
  --tasks.[N].outputs.[N].name
    optional    string    body    子任务的参数名称，长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。需要和已有应用的参数名称一致。
  --tasks.[N].outputs.[N].source
    optional    string    body    子任务的参数类型，不填默认为MANUAL
  --tasks.[N].outputs.[N].values.[N]
    optional    array<string>    body    子任务的参数数值，根据参数类型进行合法性校验
  --tasks.[N].resources.cpu
    optional    string    body    cpu申请使用量，取值范围[0.1-128]，单位C，支持一位小数。对于应用，不填默认1C；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --tasks.[N].resources.cpu_type
    optional    string    body    cpu架构类型，不填默认X86
  --tasks.[N].resources.gpu
    optional    string    body    gpu申请使用量，取值范围[0-16]，仅支持整数，D910有特殊约束，申请数量需要是0,1,2,4,8。对于应用，不填默认0；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --tasks.[N].resources.gpu_type
    optional    string    body    gpu架构类型，取值范围 ' '|GPU|D910|D310。对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --tasks.[N].resources.memory
    optional    string    body    内存申请使用量，取值范围[0.1-3072]，单位G，支持一位小数。对于应用，不填默认1G；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --tasks.[N].task_name
    optional    string    body    子任务实际名称，取值范围[1,32]，只能以大小写字母开头，由大小写字母、数字、中划线（-）、下划线（_）组成，以大小写字符或数字结尾。需要和已有子任务的名称一致。
  --timeout
    optional    integer    body    作业执行超时时长，取值范围: [1, 144000]，单位：分钟，默认数值1440
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth ExecuteJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ExecuteJob/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description",
    "io_acc_expected_usage": 100,
    "io_acc_id": "FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF",
    "labels": [
      {}
    ],
    "name": "demo-job",
    "node_labels": [
      {}
    ],
    "output_dir": "/job",
    "priority": 0,
    "tasks": [
      {
        "inputs": [
          {
            "name": "dir-parameter",
            "source": "MANUAL",
            "values": [
              {}
            ]
          }
        ],
        "io_acc_type": "SFS",
        "output_dir": "/job",
        "outputs": [
          {
            "name": "dir-parameter",
            "source": "MANUAL",
            "values": [
              {}
            ]
          }
        ],
        "resources": {
          "cpu": "1C",
          "cpu_type": "X86",
          "gpu": "0",
          "gpu_type": "GPU",
          "memory": "1G"
        },
        "task_name": "app1-1"
      }
    ],
    "timeout": 1440,
    "tool_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
    "tool_type": "workflow"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth ExecuteJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    作业id
  max_platform_flavor.cpu
    string    cpu申请使用量，取值范围[0.1-128]，单位C，支持一位小数。对于应用，不填默认1C；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  max_platform_flavor.cpu_type
    string    cpu架构类型，不填默认X86
  max_platform_flavor.memory
    string    内存申请使用量，取值范围[0.1-3072]，单位G，支持一位小数。对于应用，不填默认1G；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  max_platform_flavor.gpu_type
    string    gpu架构类型，取值范围 ' '|GPU|D910|D310。对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  max_platform_flavor.gpu
    string    gpu申请使用量，取值范围[0-16]，仅支持整数，D910有特殊约束，申请数量需要是0,1,2,4,8。对于应用，不填默认0；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  app_infos.[N].app_id
    string    应用id
  app_infos.[N].app_name
    string    应用名称
  app_infos.[N].app_version
    string    应用版本
  app_infos.[N].app_resource.cpu
    string    cpu申请使用量，取值范围[0.1-128]，单位C，支持一位小数。对于应用，不填默认1C；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  app_infos.[N].app_resource.cpu_type
    string    cpu架构类型，不填默认X86
  app_infos.[N].app_resource.memory
    string    内存申请使用量，取值范围[0.1-3072]，单位G，支持一位小数。对于应用，不填默认1G；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  app_infos.[N].app_resource.gpu_type
    string    gpu架构类型，取值范围 ' '|GPU|D910|D310。对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  app_infos.[N].app_resource.gpu
    string    gpu申请使用量，取值范围[0-16]，仅支持整数，D910有特殊约束，申请数量需要是0,1,2,4,8。对于应用，不填默认0；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  app_infos.[N].app_node_labels.[N]
    array<string>    计算节点标签
  job_info.job_name
    string    作业名称
  job_info.job_node_labels.[N]
    array<string>    计算节点标签
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_infos": [
    {
      "app_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "app_name": "demo-app",
      "app_node_labels": [
        "health.node"
      ],
      "app_version": "1.0.0"
    }
  ],
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
  "job_info": {
    "job_name": "demo-job",
    "job_node_labels": [
      "health.node"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
