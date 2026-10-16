# ShowApp

获取应用详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/apps/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
```

## 请求示例

```bash
hcloud eiHealth ShowApp/v1 --cli-profile=profileName --project_id=value --app_id=value --eihealth_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用id
  name
    string    应用名称
  version
    string    应用版本
  summary
    string    应用短描述
  description
    string    应用描述
  labels.[N]
    array<string>    应用标签
  image
    string    应用镜像
  commands.[N]
    array<string>    应用命令
  resources.cpu_type
    string    cpu架构类型，不填默认X86
  resources.cpu
    string    cpu申请使用量，取值范围[0.1-128]，单位C，支持一位小数。对于应用，不填默认1C；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  resources.memory
    string    内存申请使用量，取值范围[0.1-3072]，单位G，支持一位小数。对于应用，不填默认1G；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  resources.gpu_type
    string    gpu架构类型，取值范围 ' '|GPU|D910|D310。对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  resources.gpu
    string    gpu申请使用量，取值范围[0-16]，仅支持整数，D910有特殊约束，申请数量需要是0,1,2,4,8。对于应用，不填默认0；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  inputs.[N].name
    string    参数名称，单个应用内唯一。取值范围：长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。
  inputs.[N].description
    string    参数描述。取值范围：[0-255]
  inputs.[N].required
    boolean    参数是否必须
  inputs.[N].concurrent
    string    参数是否开启并发。当前支持vars_iter并发类型，不填表示未开启并发。
  inputs.[N].type
    string    参数类型。取值：[STRING，FILE，DIRECTORY，ENUM]
  inputs.[N].pattern
    string    提示用户参数填写的格式，取值范围：[0-64]。对于STRING类型，匹配字符串内容，比如后缀约束.fastq；对于ENUM类型，可以提示一定要在param_enum列表范围内取值；对于FILE类型，约束文件后缀类型；对于DIRECTORY类型，提示目录下需要包含哪些文件；
  inputs.[N].values.[N]
    array<string>    参数取值 如填写，只支持填一项，根据参数类型进行不同的校验
  inputs.[N].enum.[N]
    array<string>    枚举参数的取值列表，列表最大长度20，每一项字符串最长128。参数类型为ENUM时需要填此字段
  outputs.[N].name
    string    参数名称，单个应用内唯一。取值范围：长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。
  outputs.[N].description
    string    参数描述。取值范围：[0-255]
  outputs.[N].required
    boolean    参数是否必须
  outputs.[N].type
    string    参数类型。取值：[STRING，FILE，DIRECTORY，ENUM]
  outputs.[N].pattern
    string    提示用户参数填写的格式，取值范围：[0-64]。对于STRING类型，匹配字符串内容，比如后缀约束.fastq；对于ENUM类型，可以提示一定要在param_enum列表范围内取值；对于FILE类型，约束文件后缀类型；对于DIRECTORY类型，提示目录下需要包含哪些文件；
  outputs.[N].values.[N]
    array<string>    参数取值 如填写，只支持填一项，根据参数类型进行不同的校验
  outputs.[N].enum.[N]
    array<string>    枚举参数的取值列表，列表最大长度20，每一项字符串最长128。参数类型为ENUM时需要填此字段
  create_time
    string    创建应用时间
  update_time
    string    更新应用时间
  user_name
    string    创建应用的用户名
  source_project_name
    string    源项目名称
  source_resource_id
    string    源资源id
  node_labels.[N]
    array<string>    节点标签
  icon
    string    图标base64编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commands": [
    "echo eihealth;"
  ],
  "create_time": "2021-01-30T02:34:36Z",
  "description": "description",
  "icon": "data:image/png;base64,xxxxx",
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
  "image": "gwj-test-01/busybox:latest",
  "inputs": [
    {
      "concurrent": "var_iter",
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
  "labels": [
    "labelA",
    "labelB"
  ],
  "name": "demo-app",
  "node_labels": [
    "health.node"
  ],
  "outputs": [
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
  "resources": {
    "cpu": "1C",
    "cpu_type": "X86",
    "gpu": 0,
    "gpu_type": "GPU",
    "memory": "1G"
  },
  "source_project_name": "null",
  "source_resource_id": "null",
  "summary": "summary",
  "update_time": "2021-01-30T02:53:26Z",
  "user_name": "gwj-test-01",
  "version": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
