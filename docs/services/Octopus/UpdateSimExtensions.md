# UpdateSimExtensions

修改扩展文件

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PATCH /v2/{{project_id}}/sim/pm/extensions/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus UpdateSimExtensions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus UpdateSimExtensions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
  },
  "path": {
    "id": 1,
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus UpdateSimExtensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url
    string    -
  id
    integer    -
  created_at
    number    -
  updated_at
    number    -
  filename
    string    文件名称
  status
    integer    状态
  name
    string    名称
  description
    string    描述
  mount_path
    string    挂载路径
  file.url
    string    -
  file.sha256
    string    -
  file.created_at
    number    -
  file.updated_at
    number    -
  file.path
    string    -
  file.bucket
    string    -
  file.filename
    string    -
  file.ready
    boolean    -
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
