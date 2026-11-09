# UploadPythonFileJobResources

该API用于在project下的上传pyfile类型模块。
说明： 上传同名pyfile类型模块时，新模块将会覆盖旧模块。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/resources/pyfiles`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DLI UploadPythonFileJobResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UploadPythonFileJobResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group": "gatk",
    "paths": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI UploadPythonFileJobResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    资源模块上传的unix时间戳。
  description
    string    资源模块描述。
  details.[N].create_time
    integer    资源包上传的unix时间。是单位为“毫秒”的时间戳。
  details.[N].is_async
    boolean    是否异步上传资源包
  details.[N].resource_name
    string    资源名。
  details.[N].resource_type
    string    资源类型。
  details.[N].status
    string    "UPLOADING"表示正在上传。"READY"表示资源包已上传。"FAILED"表示资源包上传失败。
  details.[N].underlying_name
    string    资源包在队列中的名字。
  details.[N].update_time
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
  resources.[N]
    array<string>    该资源模块包含的资源包名列表。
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
