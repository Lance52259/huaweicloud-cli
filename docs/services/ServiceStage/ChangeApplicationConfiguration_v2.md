# ChangeApplicationConfiguration

通过此API修改应用配置信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cas/applications/{{application_id}}/configuration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --configuration.env.[N].name
    required    string    body    环境变量名称。
  --configuration.env.[N].value
    required    string    body    环境变量取值。
  --environment_id
    required    string    body    环境ID。
```

## 请求示例

1. 执行 `hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton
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
hcloud ServiceStage ChangeApplicationConfiguration/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_id
    string    应用ID。
  configuration
    object    应用配置信息。
  configuration.env
    array    应用组件环境变量。
  configuration.env.name
    string    环境变量名称。
  configuration.env.value
    string    环境变量取值。
  environment_id
    string    环境ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_id": "fdd7889d-eef8-4db1-befc-7037b02d949e",
  "configuration": {
    "env": [
      {
        "name": "app-env",
        "value": "env"
      }
    ]
  },
  "environment_id": "0fa75dfe-0d32-4bc1-848b-8008cf3f2567"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
