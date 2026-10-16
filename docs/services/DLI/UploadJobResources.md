# UploadJobResources

该API用于上传分组资源到某个project下。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/resources`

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
    required    string    body    将要创建的分组名。
  --kind
    required    string    body    分组资源文件的类型。
    说明：上传的同一组资源包含不同文件类型时，均选择“file”类型作为这次上传文件的类型。
  --paths.[N]
    required    array<string>    body    用户OBS对象路径列表，OBS对象路径为OBS对象URL。
  --is_async
    optional    boolean    body    是否异步上传资源包
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. 执行 `hcloud DLI UploadJobResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UploadJobResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group": "value",
    "is_async": true,
    "kind": "value",
    "paths": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI UploadJobResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    模块上传的unix时间戳。
  details
    array    分组资源包的详细信息。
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
    boolean    本次上传是同步还是异步
  owner
    string    资源包拥有者
  resources
    array    该模块包含的资源包名列表。
  status
    string    上传分组资源状态。
  update_time
    integer    模块更新的unix时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1551334579654,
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
  "group_name": "gatk",
  "is_async": true,
  "owner": "string",
  "resources": [
    "string"
  ],
  "status": "READY",
  "update_time": 1551345369070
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
