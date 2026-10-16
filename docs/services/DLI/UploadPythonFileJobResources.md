# UploadPythonFileJobResources

该API用于在project下的上传pyfile类型模块。
说明： 上传同名pyfile类型模块时，新模块将会覆盖旧模块。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/resources/pyfiles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --USER-ID
    optional    string    header    -
  --group
    required    string    body    所属资源分组名。
  --paths.[N]
    required    array<string>    body    用户OBS对象路径列表，OBS对象路径为OBS对象URL。
```

## 请求示例

1. 执行 `hcloud DLI UploadPythonFileJobResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UploadPythonFileJobResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group": "value",
    "paths": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI UploadPythonFileJobResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    资源模块上传的unix时间戳。
  description
    string    资源模块描述。
  details
    array    分组资源包的详细信息
  details.create_time
    integer    资源包上传的unix时间。是单位为“毫秒”的时间戳。
  details.is_async
    boolean    是否异步上传资源包
  details.resource_name
    string    资源名。
  details.resource_type
    string    资源类型。
  details.status
    string    "UPLOADING"表示正在上传。"READY"表示资源包已上传。"FAILED"表示资源包上传失败。
  details.underlying_name
    string    资源包在队列中的名字。
  details.update_time
    integer    更新已上传资源包的unix时间。是单位为“毫秒”的时间戳
  group_name
    string    模块名。
  is_async
    boolean    是否使用异步方式上传资源包。默认值为“false”，表示不使用异步方式。推荐使用异步方式上传资源包。
  module_name
    string    资源模块名
  module_type
    string    资源模块类型。jar:用户jar文件;pyFile:用户python文件;file:用户文件
  owner
    string    资源包拥有者
  resources
    array    该资源模块包含的资源包名列表。
  status
    string    "UPLOADING"表示正在上传。
    "READY"表示模块包已上传。
    "FAILED"表示模块包上传失败。
  update_time
    integer    资源模块更新的unix时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1521532893736,
  "description": "string",
  "details": [
    {
      "create_time": 0,
      "is_async": true,
      "resource_name": "string",
      "resource_type": "gatk",
      "status": "string",
      "underlying_name": "string",
      "update_time": 0
    }
  ],
  "group_name": "string",
  "is_async": true,
  "module_name": "string",
  "module_type": "string",
  "owner": "string",
  "resources": [
    "string"
  ],
  "status": "READY",
  "update_time": 1521552364503
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
