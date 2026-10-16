# ModifyApplicationConfiguration

此API通过应用ID修改应用配置。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/cas/applications/{{application_id}}/configuration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
  --configuration.env.[N].name
    required    string    body    -
  --configuration.env.[N].value
    required    string    body    -
  --environment_id
    required    string    body    -
```

## 请求示例

1. 执行 `hcloud ServiceStage ModifyApplicationConfiguration/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ModifyApplicationConfiguration/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configuration": {
      "env": [
        {
          "name": "value",
          "value": "value"
        }
      ]
    },
    "environment_id": "value"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage ModifyApplicationConfiguration/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_id
    string    -
  configuration
    object    application common configuration
  configuration.env
    array    application environment parameters
  configuration.env.name
    string    environment name
  configuration.env.value
    string    environment value
  environment_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_id": "string",
  "configuration": {
    "env": [
      {
        "name": "string",
        "value": "string"
      }
    ]
  },
  "environment_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
