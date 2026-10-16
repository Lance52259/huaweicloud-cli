# ShowSimExtension

A DRF ViewSet for Extensions.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/extensions/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    -
```

## 请求示例

```bash
hcloud Octopus ShowSimExtension --cli-profile=profileName --project_id=value --id=value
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
    string    扩展文件信息。
  file.bucket
    string    bucket信息。
  file.created_at
    number    创建时间。
  file.filename
    string    文件名。
  file.path
    string    path信息。
  file.ready
    boolean    文件状态。完成文件上传状态为true，未完成文件上传状态为false。
  file.sha256
    string    文件sha256值。
  file.updated_at
    number    更新时间。
  file.url
    string    文件资源地址。
  filename
    string    文件名称
  id
    integer    -
  mount_path
    string    加载路径
  name
    string    名称
  status
    integer    -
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
