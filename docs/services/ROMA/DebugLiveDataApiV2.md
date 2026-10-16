# DebugLiveDataApiV2

测试后端API是否可用。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/test`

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
  --parameters.[N].default
    optional    string    body    参数默认值
  --parameters.[N].description
    optional    string    body    参数描述
    
    不支持<，>字符
  --parameters.[N].in
    optional    string    body    该参数在调用API时候所放的位置：
    - Headers ：放于请求头
    - Parameters ：放于请求参数
    - Body：放于请求体
  --parameters.[N].name
    optional    string    body    参数名称：
    - 参数位于Headers、 Parameters时，用户自行定义，支持英文、数字、点、中划线、下划线，且需要英文开头，不区分大小写。
    - 参数位于Body时候，参数以application/json、application/xml、application/text为名，但实际是以请求body里的键值对作为参数名和参数值，比如请求消息样例，参数名为application/json，参数值为{\"table\":\"apic01\",\"id\":\"1\"}，后端取table：apic01，id：1这两个键值对作为入参。
    - 注意：定义参数不要重名，否则会覆盖掉，当Headers、Parameters重复时候，Parameters会被覆盖，当Parameters和Body里的键值对重复时候，Parameters会被覆盖。
  --parameters.[N].required
    optional    boolean    body    参数是否必须。true：必须，false：不必须
```

## 请求示例

1. 执行 `hcloud ROMA DebugLiveDataApiV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA DebugLiveDataApiV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "parameters": [
      {
        "default": "value",
        "description": "value",
        "in": "value",
        "name": "value",
        "required": true
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "ld_api_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA DebugLiveDataApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  test_status_code
    string    测试返回的状态码
  test_request
    string    测试的请求内容
  test_used_time
    integer    测试耗时
  test_operator
    string    测试者的项目编号
  test_response
    string    测试的响应内容
  test_method
    string    测试的请求方法
  test_id
    integer    测试编号
  test_date
    string    测试时间
  ld_api_id
    string    后端API编号
  debug_log.[N]
    array<string>    本次测试日志列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "debug_log": [
    "2021-04-20 16:52:47 | 226e613ca72f4997b87def5445dac75c | 111",
    "2021-04-20 16:52:47 | 226e613ca72f4997b87def5445dac75c | message:bbb"
  ],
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
