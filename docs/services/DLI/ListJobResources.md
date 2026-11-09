# ListJobResources

该API用于查看某个project下的所有资源，其中包含Group。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/resources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --kind
    optional    string    query    -
  --tags
    optional    string    query    -
```

## 请求示例

```bash
hcloud DLI ListJobResources --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  groups.[N].create_time
    integer    -
  groups.[N].details.[N].create_time
    integer    资源包上传的unix时间戳。
  groups.[N].details.[N].owner
    string    资源包拥有者。
  groups.[N].details.[N].resource_name
    string    资源名。
  groups.[N].details.[N].resource_type
    string    资源类型。
  groups.[N].details.[N].status
    string    "UPLOADING"表示正在上传。
    "READY"表示资源包已上传 。
    "FAILED"表示资源包上传失败。
  groups.[N].details.[N].underlying_name
    string    资源包在队列中的名字。
  groups.[N].details.[N].update_time
    integer    更新已上传资源包的unix时间戳。
  groups.[N].group_name
    string    -
  groups.[N].is_async
    boolean    -
  groups.[N].owner
    string    -
  groups.[N].resources.[N]
    array<string>    -
  groups.[N].status
    string    -
  groups.[N].update_time
    integer    -
  modules.[N].create_time
    integer    模块上传的unix时间。
  modules.[N].description
    string    模块描述。
  modules.[N].module_name
    string    模块名。
  modules.[N].module_type
    string    模块类型。
  modules.[N].resources.[N]
    array<string>    该模块包含的资源包名列表。
  modules.[N].status
    string    "UPLOADING"表示正在上传
    "READY"表示模块包已上传
    "FAILED"表示模块包上传失败
  modules.[N].update_time
    integer    模块更新的unix时间。
  resources.[N].create_time
    integer    资源包上传的unix时间戳。
  resources.[N].owner
    string    资源包拥有者。
  resources.[N].resource_name
    string    资源名。
  resources.[N].resource_type
    string    资源类型。
  resources.[N].status
    string    "UPLOADING"表示正在上传。
    "READY"表示资源包已上传 。
    "FAILED"表示资源包上传失败。
  resources.[N].underlying_name
    string    资源包在队列中的名字。
  resources.[N].update_time
    integer    更新已上传资源包的unix时间戳。
  total
    integer    资源包返回总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "create_time": 0,
      "details": [
        {
          "create_time": "1521532893736",
          "owner": "string",
          "resource_name": "luxor-router-1.1.1.jar",
          "resource_type": "jar",
          "status": "READY",
          "underlying_name": "3efffb4f-40e9-455e-8b5a-a23b4d355e46_luxor-router-1.1.1.jar",
          "update_time": "1521552364503"
        }
      ],
      "group_name": "string",
      "is_async": true,
      "owner": "string",
      "resources": [
        "string"
      ],
      "status": "string",
      "update_time": 0
    }
  ],
  "modules": [
    {
      "create_time": 0,
      "description": "jar dependencies required for genome analysis",
      "module_name": "sys.dli.gatk",
      "module_type": "jar",
      "resources": [
        "string"
      ],
      "status": "READY",
      "update_time": 0
    }
  ],
  "resources": [
    {
      "create_time": "1521532893736",
      "owner": "string",
      "resource_name": "luxor-router-1.1.1.jar",
      "resource_type": "jar",
      "status": "READY",
      "underlying_name": "3efffb4f-40e9-455e-8b5a-a23b4d355e46_luxor-router-1.1.1.jar",
      "update_time": "1521552364503"
    }
  ],
  "total": 1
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
