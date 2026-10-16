# ListStacksByTag

获取标签所有技术栈

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/stacks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tags
    optional    array<string>    query    技术栈标签。默认为空值，查询全部。
    例如：Java,CPP,GO,Python;可查询多个标签
```

## 请求示例

1. 执行 `hcloud CloudIDE ListStacksByTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE ListStacksByTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "tags": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudIDE ListStacksByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stack.stack_list.[N].arm_config.attributes.specs.[N]
    array<string>    规格列表
  stack.stack_list.[N].arm_config.attributes.suggest
    string    提示id
  stack.stack_list.[N].arm_config.attributes.suggest_title
    string    提示信息
  stack.stack_list.[N].arm_config.attributes.volumes.[N]
    array<string>    卷容量列表
  stack.stack_list.[N].arm_config.recipe.content
    string    镜像内容
  stack.stack_list.[N].arm_config.recipe.type
    string    镜像类型
  stack.stack_list.[N].config.attributes.specs.[N]
    array<string>    规格列表
  stack.stack_list.[N].config.attributes.suggest
    string    提示id
  stack.stack_list.[N].config.attributes.suggest_title
    string    提示信息
  stack.stack_list.[N].config.attributes.volumes.[N]
    array<string>    卷容量列表
  stack.stack_list.[N].config.recipe.content
    string    镜像内容
  stack.stack_list.[N].config.recipe.type
    string    镜像类型
  stack.stack_list.[N].creator
    string    创建人
  stack.stack_list.[N].description
    string    描述
  stack.stack_list.[N].disable
    boolean    是否可用
  stack.stack_list.[N].id
    integer    id
  stack.stack_list.[N].label
    string    标签
  stack.stack_list.[N].logo
    string    图标
  stack.stack_list.[N].name
    string    技术栈名称
  stack.stack_list.[N].scope
    string    范围
  stack.stack_list.[N].stack_id
    string    技术栈ID，通过技术栈管理ListStacks接口获取。
  stack.stack_list.[N].tags.[N]
    array<string>    tags
  stack.tags.[N]
    array<string>    技术栈tag集合
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stack": {
    "stack_list": [
      {
        "arm_config": {
          "attributes": {
            "specs": [
              "4U8G"
            ],
            "volumes": [
              "5GB",
              "10GB",
              "20GB"
            ]
          },
          "recipe": {
            "content": "hishell-all-in-one:alpha",
            "type": "dockerimage"
          }
        },
        "config": {
          "attributes": {
            "specs": [
              "2U4G"
            ],
            "volumes": [
              "5GB",
              "10GB",
              "20GB"
            ]
          },
          "recipe": {
            "content": "hishell-all-in-one:alpha",
            "type": "dockerimage"
          }
        },
        "creator": "ide",
        "description": "支持Java、Python、JS/TS等多种语言",
        "disable": false,
        "id": 1,
        "name": "All in One",
        "scope": "general",
        "stack_id": "all",
        "tags": [
          "Java",
          "Maven",
          "CPP",
          "JavaScript",
          "Vue",
          "GO",
          "Node.js",
          "Ruby",
          "Python",
          "ServiceComb"
        ]
      }
    ],
    "tags": [
      "Java",
      "Maven",
      "CPP",
      "Vue",
      "ServiceComb",
      "Blockchain",
      "GO",
      "Node.js",
      "Quantum",
      "JavaScript",
      "Ruby",
      "Python"
    ]
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
