# ListApisV2

查看API列表，返回API详细信息、发布信息等，但不能查看到后端服务信息。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --auth_type
    optional    string    query    授权类型
  --env_id
    optional    string    query    发布的环境编号
  --group_id
    optional    string    query    API分组编号
  --id
    optional    string    query    API编号
  --limit
    optional    integer    query    每页显示的条目数量
  --name
    optional    string    query    API名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，多个参数需要支持精确匹配时参数之间使用“,”隔开。
    
    目前仅支持name，req_uri，vpc_channel_name。
  --req_method
    optional    string    query    请求方法
  --req_protocol
    optional    string    query    请求协议
  --req_uri
    optional    string    query    请求路径
  --roma_app_id
    optional    string    query    集成应用编号
  --roma_app_name
    optional    string    query    集成应用名称
  --type
    optional    integer    query    API类型
  --vpc_channel_id
    optional    string    query    负载通道编号
  --vpc_channel_name
    optional    string    query    负载通道名称。
```

## 请求示例

1. 执行 `hcloud ROMA ListApisV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListApisV2 --skeleton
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
    "roma_app_id": "value",
    "roma_app_name": "value",
    "type": 1,
    "vpc_channel_id": "value",
    "vpc_channel_name": "value"
  }
}
```

```bash
hcloud ROMA ListApisV2 --cli-profile=profileName --cli-jsonInput=request.json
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
      "api_group_info": null,
      "arrange_necessary": 2,
      "auth_opt": {
        "app_code_auth_type": "DISABLE"
      },
      "auth_type": "AUTHORIZER",
      "authorizer_id": "8d0443832a194eaa84244e0c1c1912ac",
      "backend_api": null,
      "backend_type": "HTTP",
      "body_remark": "",
      "cors": false,
      "domain_name": "",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "group_version": "V1",
      "id": "5f918d104dc84480a75166ba99efff21",
      "ld_api_id": "",
      "match_mode": "NORMAL",
      "name": "Api_http",
      "publish_id": "6f918d104dc84480a75166ba99efff41",
      "publish_time": "2020-07-31 12:42:51",
      "register_time": "2020-07-31T12:42:51Z",
      "remark": "Web backend API",
      "req_method": "GET",
      "req_params": null,
      "req_protocol": "HTTPS",
      "req_uri": "/test/http",
      "result_failure_sample": "",
      "result_normal_sample": "",
      "roma_app_id": "f37f5e81d9cb4424bf704ef2b0ac7600",
      "roma_app_name": "roma-3xfg",
      "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "run_env_name": "RELEASE",
      "status": 1,
      "tags": [
        "webApi"
      ],
      "type": 1,
      "update_time": "2020-08-02T16:32:47.046289Z",
      "version": "V0.0.1"
    }
  ],
  "size": 1,
  "total": 1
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
