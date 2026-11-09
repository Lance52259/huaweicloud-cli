# CreateApp

创建应用

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --commands.[N]
    required    array<string>    body    docker启动时执行命令 取值范围[1-300]，单个命令长度取值范围[0-256]，不能包含中文字符
  --image
    required    string    body    docker镜像地址 取值范围[5-255]，不能包含中文字符
  --name
    required    string    body    应用名称 目标应用名称 取值范围：长度为[1,56]，以大小写字母开头，允许出现中划线(-)、下划线(_)、小写字母和数字，且必须以大小写字母或数字结尾。
  --version
    required    string    body    应用版本 取值范围：[1,24]，以小写字母或数字或大写字母开头，允许出现中划线，必须以小写字母或数字或大写字母结尾。更新应用时，应用版本不支持修改。
  --description
    optional    string    body    应用描述 取值范围[0,65535]，后续支持markdown文本
  --icon
    optional    string    body    图标base64编码
  --inputs.[N].concurrent
    optional    string    body    参数是否开启并发。当前支持vars_iter并发类型，不填表示未开启并发。
  --inputs.[N].description
    optional    string    body    参数描述。取值范围：[0-255]
  --inputs.[N].enum.[N]
    optional    array<string>    body    枚举参数的取值列表，列表最大长度20，每一项字符串最长128。参数类型为ENUM时需要填此字段
  --inputs.[N].name
    optional    string    body    参数名称，单个应用内唯一。取值范围：长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。
  --inputs.[N].pattern
    optional    string    body    提示用户参数填写的格式，取值范围：[0-64]。对于STRING类型，匹配字符串内容，比如后缀约束.fastq；对于ENUM类型，可以提示一定要在param_enum列表范围内取值；对于FILE类型，约束文件后缀类型；对于DIRECTORY类型，提示目录下需要包含哪些文件；
  --inputs.[N].required
    optional    boolean    body    参数是否必须
  --inputs.[N].type
    optional    string    body    参数类型。取值：[STRING，FILE，DIRECTORY，ENUM]
  --inputs.[N].values.[N]
    optional    array<string>    body    参数取值 如填写，只支持填一项，根据参数类型进行不同的校验
  --labels.[N]
    optional    array<string>    body    应用标签 取值范围[0,5]，单个标签最大长度32字符，支持中文、字母、数字、空格、下划线和中划线，且不能以空格开头或者结尾。
  --node_labels.[N]
    optional    array<string>    body    节点标签 取值范围[0,1]，单个标签最大长度63字符
  --outputs.[N].description
    optional    string    body    参数描述。取值范围：[0-255]
  --outputs.[N].enum.[N]
    optional    array<string>    body    枚举参数的取值列表，列表最大长度20，每一项字符串最长128。参数类型为ENUM时需要填此字段
  --outputs.[N].name
    optional    string    body    参数名称，单个应用内唯一。取值范围：长度为[1,32]，以小写字母开头，允许出现中划线(-)、小写字母和数字，且必须以小写字母或数字结尾。
  --outputs.[N].pattern
    optional    string    body    提示用户参数填写的格式，取值范围：[0-64]。对于STRING类型，匹配字符串内容，比如后缀约束.fastq；对于ENUM类型，可以提示一定要在param_enum列表范围内取值；对于FILE类型，约束文件后缀类型；对于DIRECTORY类型，提示目录下需要包含哪些文件；
  --outputs.[N].required
    optional    boolean    body    参数是否必须
  --outputs.[N].type
    optional    string    body    参数类型。取值：[STRING，FILE，DIRECTORY，ENUM]
  --outputs.[N].values.[N]
    optional    array<string>    body    参数取值 如填写，只支持填一项，根据参数类型进行不同的校验
  --resources.cpu
    optional    string    body    cpu申请使用量，取值范围[0.1-128]，单位C，支持一位小数。对于应用，不填默认1C；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --resources.cpu_type
    optional    string    body    cpu架构类型，不填默认X86
  --resources.gpu
    optional    string    body    gpu申请使用量，取值范围[0-16]，仅支持整数，D910有特殊约束，申请数量需要是0,1,2,4,8。对于应用，不填默认0；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --resources.gpu_type
    optional    string    body    gpu架构类型，取值范围 ' '|GPU|D910|D310。对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --resources.memory
    optional    string    body    内存申请使用量，取值范围[0.1-3072]，单位G，支持一位小数。对于应用，不填默认1G；对于流程和作业，不填默认使用前一级的配置，填值会覆盖更新。覆盖关系：作业->流程->应用
  --summary
    optional    string    body    应用简述 取值范围[0,128]
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateApp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateApp/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "commands": [
      {}
    ],
    "description": "description",
    "icon": "data:image/svg+xml;base64,PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiPz4KPHN2ZyB3aWR0aD0iMTZweCIgaGVpZ2h0PSIxNnB4IiB2aWV3Qm94PSIwIDAgMTYgMTYiIHZlcnNpb249IjEuMSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIiB4bWxuczp4bGluaz0iaHR0cDovL3d3dy53My5vcmcvMTk5OS94bGluayI+CiAgICA8IS0tIEdlbmVyYXRvcjogU2tldGNoIDU2LjMgKDgxNzE2KSAtIGh0dHBzOi8vc2tldGNoLmNvbSAtLT4KICAgIDx0aXRsZT50YWJsZS1zdWNjZXNzPC90aXRsZT4KICAgIDxkZXNjPkNyZWF0ZWQgd2l0aCBTa2V0Y2guPC9kZXNjPgogICAgPGcgaWQ9Iumhtemdoi0xIiBzdHJva2U9Im5vbmUiIHN0cm9rZS13aWR0aD0iMSIgZmlsbD0ibm9uZSIgZmlsbC1ydWxlPSJldmVub2RkIj4KICAgICAgICA8ZyBpZD0iSWNvbiIgdHJhbnNmb3JtPSJ0cmFuc2xhdGUoLTI0LjAwMDAwMCwgLTE5Ny4wMDAwMDApIj4KICAgICAgICAgICAgPGcgaWQ9IuaIkOWKnyIgdHJhbnNmb3JtPSJ0cmFuc2xhdGUoMjQuMDAwMDAwLCAxOTcuMDAwMDAwKSI+CiAgICAgICAgICAgICAgICA8cGF0aCBkPSJNOCwwIEMzLjU4MiwwIDAsMy41ODIgMCw4IEMwLDEyLjQxOCAzLjU4MiwxNiA4LDE2IEMxMi40MTgsMTYgMTYsMTIuNDE4IDE2LDggQzE2LDMuNTgyIDEyLjQxOCwwIDgsMCBaIiBpZD0i5b2i54q2IiBmaWxsPSIjNjNBQzZEIiBmaWxsLXJ1bGU9Im5vbnplcm8iPjwvcGF0aD4KICAgICAgICAgICAgICAgIDxwb2x5Z29uIGlkPSLot6/lvoQiIGZpbGw9IiNGRkZGRkYiIHBvaW50cz0iNi45MDcgMTIuMDcxIDMuMDcxIDguMjM2IDQuNDg1IDYuODIyIDYuOTA2IDkuMjQzIDExLjUxNCA0LjYzNiAxMi45MjggNi4wNSI+PC9wb2x5Z29uPgogICAgICAgICAgICA8L2c+CiAgICAgICAgPC9nPgogICAgPC9nPgo8L3N2Zz4=",
    "image": "gwj-test-01/busybox:latest",
    "inputs": [
      {
        "concurrent": "vars_iter",
        "description": "parameter description",
        "enum": [
          {}
        ],
        "name": "dir-parameter-in",
        "pattern": "*.fastq",
        "required": true,
        "type": "DIRECTORY",
        "values": [
          {}
        ]
      }
    ],
    "labels": [
      {}
    ],
    "name": "demo-app-{@UniqueIndex}",
    "node_labels": [
      {}
    ],
    "outputs": [
      {
        "description": "parameter description",
        "enum": [
          {}
        ],
        "name": "dir-parameter-out",
        "pattern": "*.fastq",
        "required": true,
        "type": "DIRECTORY",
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
    "summary": "summary",
    "version": "1.0.{@UniqueIndex}"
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
hcloud eiHealth CreateApp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    应用id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
