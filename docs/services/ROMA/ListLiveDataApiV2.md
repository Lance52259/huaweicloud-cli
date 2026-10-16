# ListLiveDataApiV2

获取某个实例下的所有后端API。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --app_id
    optional    string    query    后端API归属的集成应用编号
  --app_name
    optional    string    query    后端API归属的集成应用名称
  --limit
    optional    integer    query    每页显示的条目数量
  --name
    optional    string    query    后端API名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --path
    optional    string    query    后端API请求路径
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，多个参数需要支持精确匹配时参数之间使用“,”隔开。
    
    当前支持name，path，status。
  --status
    optional    string    query    后端API状态，支持1，3，4，分别表示待开发，开发中和已部署状态
```

## 请求示例

1. 执行 `hcloud ROMA ListLiveDataApiV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListLiveDataApiV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "path": "value",
    "precise_search": "value",
    "status": "value"
  }
}
```

```bash
hcloud ROMA ListLiveDataApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  apis.[N]
    array<string>    后端API详情
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "content_type": "json",
      "created_time": "2020-09-18T09:25:59Z",
      "description": "",
      "id": "bd42841c20184da6bbf457c6d8a06e37",
      "instance": "f0fa1789-3b76-433b-a787-9892951c620e",
      "method": "GET",
      "modified_time": "2020-09-18T09:37:28Z",
      "name": "livedata_api_demo",
      "parameters": [],
      "path": "/test/function",
      "return_format": false,
      "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
      "roma_app_name": "app-demo",
      "scripts": [],
      "status": 1,
      "type": "",
      "version": "1.0.1"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
