# ModifyResourceInEnvironment

此API用来通过环境ID修改环境资源。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/cas/environments/{{environment_id}}/resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --environment_id
    required    string    path    环境id
  --resources.[N].id
    required    string    body    -
  --resources.[N].type
    required    string    body    -
  --resources.[N].name
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud ServiceStage ModifyResourceInEnvironment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ModifyResourceInEnvironment/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resources": [
      {
        "id": "value",
        "name": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "environment_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage ModifyResourceInEnvironment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources
    array    -
  resources.id
    string    -
  resources.name
    string    -
  resources.type
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "id": "string",
      "name": "string",
      "type": "vpc"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
