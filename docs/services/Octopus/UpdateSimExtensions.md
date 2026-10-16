# UpdateSimExtensions

修改扩展文件

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PATCH /v2/{{project_id}}/sim/pm/extensions/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    A unique integer value identifying this extension.
  --mount_path
    required    string    body    挂载路径
  --name
    required    string    body    名称
  --created_at
    optional    number    body    -
  --description
    optional    string    body    描述
  --file.bucket
    optional    string    body    -
  --file.created_at
    optional    number    body    -
  --file.filename
    optional    string    body    -
  --file.path
    optional    string    body    -
  --file.ready
    optional    boolean    body    -
  --file.sha256
    optional    string    body    -
  --file.updated_at
    optional    number    body    -
  --file.url
    optional    string    body    -
  --filename
    optional    string    body    文件名称
  --id
    optional    integer    body    -
  --status
    optional    integer    body    状态
  --updated_at
    optional    number    body    -
  --url
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud Octopus UpdateSimExtensions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus UpdateSimExtensions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "created_at": 1,
    "description": "value",
    "file": {
      "bucket": "value",
      "created_at": 1,
      "filename": "value",
      "path": "value",
      "ready": true,
      "sha256": "value",
      "updated_at": 1,
      "url": "value"
    },
    "filename": "value",
    "id": 1,
    "mount_path": "value",
    "name": "value",
    "status": 1,
    "updated_at": 1,
    "url": "value"
  },
  "path": {
    "id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud Octopus UpdateSimExtensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_at
    number    -
  description
    string    描述
  file
    string    -
  file.bucket
    string    -
  file.created_at
    number    -
  file.filename
    string    -
  file.path
    string    -
  file.ready
    boolean    -
  file.sha256
    string    -
  file.updated_at
    number    -
  file.url
    string    -
  filename
    string    文件名称
  id
    integer    -
  mount_path
    string    挂载路径
  name
    string    名称
  status
    integer    状态
  updated_at
    number    -
  url
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": 0,
  "description": "string",
  "file": {
    "bucket": "string",
    "created_at": 0,
    "filename": "string",
    "path": "string",
    "ready": true,
    "sha256": "string",
    "updated_at": 0,
    "url": "string"
  },
  "filename": "string",
  "id": 0,
  "mount_path": "string",
  "name": "string",
  "status": 0,
  "updated_at": 0,
  "url": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
