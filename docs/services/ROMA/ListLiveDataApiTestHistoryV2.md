# ListLiveDataApiTestHistoryV2

在某个实例中查询后端API的测试结果。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/test`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --ld_api_id
    required    string    path    后端API的编号
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

1. 执行 `hcloud ROMA ListLiveDataApiTestHistoryV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListLiveDataApiTestHistoryV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "ld_api_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ROMA ListLiveDataApiTestHistoryV2 --cli-profile=profileName --cli-jsonInput=request.json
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
  histories.[N].test_status_code
    string    测试返回的状态码
  histories.[N].test_request
    string    测试的请求内容
  histories.[N].test_used_time
    integer    测试耗时
  histories.[N].test_operator
    string    测试者的项目编号
  histories.[N].test_response
    string    测试的响应内容
  histories.[N].test_method
    string    测试的请求方法
  histories.[N].test_id
    integer    测试编号
  histories.[N].test_date
    string    测试时间
  histories.[N].ld_api_id
    string    后端API编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "ld_api_id": "bd42841c20184da6bbf457c6d8a06e37",
      "test_date": "2020-09-19T06:40:52Z",
      "test_id": 2524356,
      "test_method": "GET",
      "test_operator": "73d69ae0cfcf460190522d06b60f05ad",
      "test_request": "{\"apiUUID\":\"bd42841c20184da6bbf457c6d8a06e37\",\"method\":\"GET\",\"params\":[{\"paramDesc\":\"\",\"paramName\":\"header\",\"paramRequired\":\"0\",\"paramType\":\"Headers\",\"paramValue\":\"test\"}],\"testUrl\":\"/test/function\"}",
      "test_response": "Hello world!",
      "test_status_code": "200",
      "test_used_time": 29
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
  "error_code": "APIG.3084",
  "error_msg": "The livedata API does not exist, id: bd42841c20184da6bbf457c6d8a06e37"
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
