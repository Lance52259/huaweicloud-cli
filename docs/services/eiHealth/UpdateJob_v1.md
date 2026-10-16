# UpdateJob

更新作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --job_id
    required    string    path    作业id
  --tasks.[N].task_name
    required    string    body    子任务实际名称，取值范围[1,32]，只能以大小写字母开头，由大小写字母、数字、中划线（-）、下划线（_）组成，以大小写字符或数字结尾。需要和已有子任务的名称一致。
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
```

## 请求示例

1. 执行 `hcloud eiHealth UpdateJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth UpdateJob/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tasks": [
      {
        "inputs": [
          {
            "name": "value",
            "source": "value",
            "values": [
              {}
            ]
          }
        ],
        "io_acc_type": "value",
        "output_dir": "value",
        "outputs": [
          {
            "name": "value",
            "source": "value",
            "values": [
              {}
            ]
          }
        ],
        "resources": {
          "cpu": "value",
          "cpu_type": "value",
          "gpu": "value",
          "gpu_type": "value",
          "memory": "value"
        },
        "task_name": "value"
      }
    ]
  },
  "path": {
    "eihealth_project_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth UpdateJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
