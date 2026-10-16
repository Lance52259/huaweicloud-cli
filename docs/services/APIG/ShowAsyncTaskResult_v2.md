# ShowAsyncTaskResult

获取异步任务结果。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/async-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --task_id
    required    string    path    异步任务ID
```

## 请求示例

```bash
hcloud APIG ShowAsyncTaskResult/v2 --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id
  task_status
    string    异步任务状态。
    - waiting：异步任务等待处理。
    - processing：异步任务处理中。
    - succeed：异步任务执行完成。
    - failed：异步任务执行失败。
  task_type
    string    任务类型。 import_api为异步导入api，export_api为异步导出api。
  task_result
    string    任务结果。string可转成json object。
    当task_type为import_api时，字段包括API分组编号group_id、success数组、failure数组、swagger结构体、ignore数组。
      - success数组：导入成功的API，数组元素中包括4个字段，导入成功的API编号id、API请求方法method、API请求路径path、导入行为action（枚举值，update表示更新API，create表示新建API）。
      - failure数组：导入失败的API，数组元素中包括4个字段，API请求方法method、API请求路径path、导入失败的错误码error_code、导入失败的错误信息error_msg。
      - swagger结构体：包括2个字段，swagger文档编号id、导入结果说明result。
      - ignore数组：元素包括API请求方法method、API请求路径path。
      
    当task_type为export_api时，字段包括导出文件类型file_type、导出文件内容content。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "d9ce8c9eede54b3f841ec324fe0bfdc2",
  "task_result": "{\"success\":[{\"id\":\"ee93ce6815f04896b301452982b92222\",\"action\":\"create\",\"method\":\"GET\",\"path\":\"/test1\"}],\"failure\":[],\"swagger\":{\"id\":\"de1852ab6c5e4090b0bd88a02058e650\",\"result\":\"Success\"},\"group_id\":\"9100ae30705947cc9543d37cd7fb388c\"}",
  "task_status": "succeed",
  "task_type": "import_api"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified,parameterName:task_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3093",
  "error_msg": "The asynchronous task d9ce8c9eede54b3f841ec324fe0bfdc2 does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
