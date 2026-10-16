# ListApisV2

查询API列表，返回API详细信息、发布信息等，但不能查询到后端服务信息和API请求参数信息

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --auth_type
    optional    string    query    授权类型。
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  --env_id
    optional    string    query    发布的环境编号
  --group_id
    optional    string    query    API分组编号
  --id
    optional    string    query    API编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --name
    optional    string    query    API名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持name、req_uri
  --req_method
    optional    string    query    请求方法
  --req_protocol
    optional    string    query    请求协议
  --req_uri
    optional    string    query    请求路径
  --return_data_mode
    optional    string    query    指定API详情中需要包含的额外返回结果，多个参数之间使用“,”隔开，当brief和其他include参数共同使用时，brief不生效。
    目前仅支持brief，include_group，include_group_backend。
    brief：默认值，不包含额外信息。
    include_group：返回结果中包含api_group_info。
    include_group_backend：返回结果中包含backend_api。
  --tags
    optional    string    query    API标签，该参数可指定多个，多个不同的参数值为或关系；不指定或为空时，表示不筛选标签；指定为#no_tags#时，表示筛选无标签API。
  --type
    optional    integer    query    API类型。
    - 1：公有API
    - 2：私有API
  --vpc_channel_name
    optional    string    query    负载通道名称
```

## 请求示例

1. 执行 `hcloud APIG ListApisV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "auth_type": "value",
    "env_id": "value",
    "group_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "req_method": "value",
    "req_protocol": "value",
    "req_uri": "value",
    "return_data_mode": "value",
    "tags": "value",
    "type": 1,
    "vpc_channel_name": "value"
  }
}
```

```bash
hcloud APIG ListApisV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    array<string>    本次查询到的API列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "arrange_necessary": 2,
      "auth_opt": {
        "app_code_auth_type": "DISABLE"
      },
      "auth_type": "AUTHORIZER",
      "authorizer_id": "8d0443832a194eaa84244e0c1c1912ac",
      "backend_type": "HTTP",
      "cors": false,
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "group_version": "V1",
      "id": "5f918d104dc84480a75166ba99efff21",
      "match_mode": "NORMAL",
      "name": "Api_http",
      "register_time": "2020-07-31T12:42:51Z",
      "remark": "Web backend API",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/test/http",
      "sampling_param": "10",
      "sampling_strategy": "RATE",
      "status": 1,
      "tags": [
        "webApi"
      ],
      "trace_enabled": true,
      "type": 1,
      "update_time": "2020-08-02T16:32:47.046289Z",
      "version": "V0.0.1"
    },
    {
      "auth_opt": {
        "auth_code_auth_type": "DISABLE"
      },
      "auth_type": "IAM",
      "backend_type": "MOCK",
      "cors": false,
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "group_version": "V1",
      "id": "3a955b791bd24b1c9cd94c745f8d1aad",
      "match_mode": "SWA",
      "name": "Api_mock",
      "register_time": "2020-08-02T15:56:52Z",
      "remark": "Mock backend API",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/test/mock",
      "result_failure_sample": "Example failure response",
      "result_normal_sample": "Example success response",
      "status": 1,
      "tags": [
        "mockApi"
      ],
      "type": 1,
      "update_time": "2020-08-02T15:56:52Z",
      "version": "V0.0.1"
    },
    {
      "arrange_necessary": 2,
      "auth_opt": {
        "auth_code_auth_type": "DISABLE"
      },
      "auth_type": "APP",
      "backend_type": "FUNCTION",
      "cors": false,
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "group_version": "V1",
      "id": "abd9c4b2ff974888b0ba79be7e6b2763",
      "match_mode": "NORMAL",
      "name": "Api_function",
      "register_time": "2020-08-02T15:36:19Z",
      "remark": "FunctionGraph backend API",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/test/function",
      "status": 1,
      "tags": [
        "functionApi"
      ],
      "type": 1,
      "update_time": "2020-08-02T15:47:53.499266Z",
      "version": "V0.0.1"
    }
  ],
  "size": 3,
  "total": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
